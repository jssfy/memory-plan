-- MemoryPlan Seed Data: Default pricing plans
-- Run after 001_initial_schema.sql

BEGIN;

------------------------------------------------------------
-- Insert Plans
------------------------------------------------------------
INSERT INTO plans (id, name, slug, description, price_monthly, price_yearly, is_custom, sort_order) VALUES
    ('a0000000-0000-0000-0000-000000000001', 'Hobby',      'hobby',      'For personal use and exploration',                0,      0, FALSE, 1),
    ('a0000000-0000-0000-0000-000000000002', 'Starter',    'starter',    'For individuals and small projects',           1900,  19000, FALSE, 2),
    ('a0000000-0000-0000-0000-000000000003', 'Pro',        'pro',        'For professionals and growing teams',         24900, 249000, FALSE, 3),
    ('a0000000-0000-0000-0000-000000000004', 'Enterprise', 'enterprise', 'For organizations with advanced needs',           0,      0, TRUE,  4);

------------------------------------------------------------
-- Hobby Plan Features
------------------------------------------------------------
INSERT INTO plan_features (plan_id, name, key, value, value_type, sort_order) VALUES
    ('a0000000-0000-0000-0000-000000000001', 'Memos',              'memos_limit',       '200',   'number',  1),
    ('a0000000-0000-0000-0000-000000000001', 'API Calls / month',  'api_calls',         '500',   'number',  2),
    ('a0000000-0000-0000-0000-000000000001', 'Storage',            'storage_mb',        '100',   'number',  3),
    ('a0000000-0000-0000-0000-000000000001', 'Collaborators',      'collaborators',     '1',     'number',  4),
    ('a0000000-0000-0000-0000-000000000001', 'Community Support',  'community_support', 'true',  'boolean', 5),
    ('a0000000-0000-0000-0000-000000000001', 'Custom Domain',      'custom_domain',     'false', 'boolean', 6),
    ('a0000000-0000-0000-0000-000000000001', 'Analytics',          'analytics',         'false', 'boolean', 7),
    ('a0000000-0000-0000-0000-000000000001', 'Priority Support',   'priority_support',  'false', 'boolean', 8);

------------------------------------------------------------
-- Starter Plan Features
------------------------------------------------------------
INSERT INTO plan_features (plan_id, name, key, value, value_type, sort_order) VALUES
    ('a0000000-0000-0000-0000-000000000002', 'Memos',              'memos_limit',       '2000',  'number',  1),
    ('a0000000-0000-0000-0000-000000000002', 'API Calls / month',  'api_calls',         '10000', 'number',  2),
    ('a0000000-0000-0000-0000-000000000002', 'Storage',            'storage_mb',        '1000',  'number',  3),
    ('a0000000-0000-0000-0000-000000000002', 'Collaborators',      'collaborators',     '5',     'number',  4),
    ('a0000000-0000-0000-0000-000000000002', 'Community Support',  'community_support', 'true',  'boolean', 5),
    ('a0000000-0000-0000-0000-000000000002', 'Custom Domain',      'custom_domain',     'true',  'boolean', 6),
    ('a0000000-0000-0000-0000-000000000002', 'Analytics',          'analytics',         'false', 'boolean', 7),
    ('a0000000-0000-0000-0000-000000000002', 'Priority Support',   'priority_support',  'false', 'boolean', 8);

------------------------------------------------------------
-- Pro Plan Features
------------------------------------------------------------
INSERT INTO plan_features (plan_id, name, key, value, value_type, sort_order) VALUES
    ('a0000000-0000-0000-0000-000000000003', 'Memos',              'memos_limit',       '-1',    'number',  1),
    ('a0000000-0000-0000-0000-000000000003', 'API Calls / month',  'api_calls',         '-1',    'number',  2),
    ('a0000000-0000-0000-0000-000000000003', 'Storage',            'storage_mb',        '10000', 'number',  3),
    ('a0000000-0000-0000-0000-000000000003', 'Collaborators',      'collaborators',     '20',    'number',  4),
    ('a0000000-0000-0000-0000-000000000003', 'Community Support',  'community_support', 'true',  'boolean', 5),
    ('a0000000-0000-0000-0000-000000000003', 'Custom Domain',      'custom_domain',     'true',  'boolean', 6),
    ('a0000000-0000-0000-0000-000000000003', 'Analytics',          'analytics',         'true',  'boolean', 7),
    ('a0000000-0000-0000-0000-000000000003', 'Priority Support',   'priority_support',  'true',  'boolean', 8);

------------------------------------------------------------
-- Enterprise Plan Features
------------------------------------------------------------
INSERT INTO plan_features (plan_id, name, key, value, value_type, sort_order) VALUES
    ('a0000000-0000-0000-0000-000000000004', 'Memos',              'memos_limit',       '-1',    'number',  1),
    ('a0000000-0000-0000-0000-000000000004', 'API Calls / month',  'api_calls',         '-1',    'number',  2),
    ('a0000000-0000-0000-0000-000000000004', 'Storage',            'storage_mb',        '-1',    'number',  3),
    ('a0000000-0000-0000-0000-000000000004', 'Collaborators',      'collaborators',     '-1',    'number',  4),
    ('a0000000-0000-0000-0000-000000000004', 'Community Support',  'community_support', 'true',  'boolean', 5),
    ('a0000000-0000-0000-0000-000000000004', 'Custom Domain',      'custom_domain',     'true',  'boolean', 6),
    ('a0000000-0000-0000-0000-000000000004', 'Analytics',          'analytics',         'true',  'boolean', 7),
    ('a0000000-0000-0000-0000-000000000004', 'Priority Support',   'priority_support',  'true',  'boolean', 8);

COMMIT;
