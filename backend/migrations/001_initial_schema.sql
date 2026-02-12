-- MemoryPlan Initial Schema Migration
-- Run: psql -d memoryplan -f 001_initial_schema.sql

BEGIN;

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

------------------------------------------------------------
-- Plans
------------------------------------------------------------
CREATE TABLE plans (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name          VARCHAR(100)  NOT NULL,
    slug          VARCHAR(100)  NOT NULL UNIQUE,
    description   TEXT          NOT NULL DEFAULT '',
    price_monthly INTEGER       NOT NULL DEFAULT 0,  -- in cents
    price_yearly  INTEGER       NOT NULL DEFAULT 0,  -- in cents
    is_custom     BOOLEAN       NOT NULL DEFAULT FALSE,
    sort_order    INTEGER       NOT NULL DEFAULT 0,
    is_active     BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_plans_slug ON plans(slug);
CREATE INDEX idx_plans_active ON plans(is_active);

------------------------------------------------------------
-- Plan Features
------------------------------------------------------------
CREATE TABLE plan_features (
    id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    plan_id    UUID         NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    name       VARCHAR(200) NOT NULL,
    key        VARCHAR(100) NOT NULL,
    value      VARCHAR(200) NOT NULL,
    value_type VARCHAR(20)  NOT NULL DEFAULT 'string', -- number, boolean, string
    sort_order INTEGER      NOT NULL DEFAULT 0
);

CREATE INDEX idx_plan_features_plan ON plan_features(plan_id);
CREATE UNIQUE INDEX idx_plan_features_plan_key ON plan_features(plan_id, key);

------------------------------------------------------------
-- Users
------------------------------------------------------------
CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    name          VARCHAR(200) NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_users_email ON users(email);

------------------------------------------------------------
-- Subscriptions
------------------------------------------------------------
CREATE TABLE subscriptions (
    id                   UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id              UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    plan_id              UUID         NOT NULL REFERENCES plans(id),
    status               VARCHAR(20)  NOT NULL DEFAULT 'active',
    billing_cycle        VARCHAR(10)  NOT NULL DEFAULT 'monthly', -- monthly, yearly
    current_period_start TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    current_period_end   TIMESTAMPTZ  NOT NULL,
    canceled_at          TIMESTAMPTZ,
    created_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_subscription_status CHECK (status IN ('active','canceled','past_due','trialing','expired')),
    CONSTRAINT chk_billing_cycle CHECK (billing_cycle IN ('monthly','yearly'))
);

CREATE INDEX idx_subscriptions_user ON subscriptions(user_id);
CREATE INDEX idx_subscriptions_status ON subscriptions(status);

------------------------------------------------------------
-- Quota Usage
------------------------------------------------------------
CREATE TABLE quota_usage (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id         UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    subscription_id UUID        NOT NULL REFERENCES subscriptions(id) ON DELETE CASCADE,
    feature_key     VARCHAR(100) NOT NULL,
    used            BIGINT      NOT NULL DEFAULT 0,
    "limit"         BIGINT      NOT NULL DEFAULT -1, -- -1 = unlimited
    period_start    TIMESTAMPTZ NOT NULL,
    period_end      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_quota_user ON quota_usage(user_id);
CREATE UNIQUE INDEX idx_quota_user_feature_period ON quota_usage(user_id, feature_key, period_start);

------------------------------------------------------------
-- Payments
------------------------------------------------------------
CREATE TABLE payments (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id         UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    subscription_id UUID        NOT NULL REFERENCES subscriptions(id),
    amount          INTEGER     NOT NULL, -- cents
    currency        VARCHAR(3)  NOT NULL DEFAULT 'USD',
    status          VARCHAR(20) NOT NULL DEFAULT 'pending',
    payment_method  VARCHAR(50) NOT NULL DEFAULT '',
    external_id     VARCHAR(200) DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_payment_status CHECK (status IN ('pending','succeeded','failed'))
);

CREATE INDEX idx_payments_user ON payments(user_id);
CREATE INDEX idx_payments_external ON payments(external_id);

------------------------------------------------------------
-- Updated_at trigger function
------------------------------------------------------------
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_plans_updated_at BEFORE UPDATE ON plans
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trg_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trg_subscriptions_updated_at BEFORE UPDATE ON subscriptions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER trg_quota_usage_updated_at BEFORE UPDATE ON quota_usage
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

COMMIT;
