# MemoryPlan - Subscription Pricing System

A full-stack subscription pricing system with 4 tiers (Hobby, Starter, Pro, Enterprise), built with Go + Gin + PostgreSQL backend and React + TypeScript + Tailwind CSS frontend.

## Architecture

```
memoryplan/
├── backend/                # Go API server
│   ├── cmd/server/         # Entry point
│   ├── internal/
│   │   ├── config/         # Environment configuration
│   │   ├── model/          # Data models & request types
│   │   ├── repository/     # Database access layer
│   │   ├── service/        # Business logic
│   │   ├── handler/        # HTTP handlers
│   │   ├── middleware/      # Auth, rate limit, logging
│   │   └── router/         # Route definitions
│   ├── migrations/         # SQL migration scripts
│   └── pkg/response/       # Standardized API responses
├── frontend/               # React SPA
│   └── src/
│       ├── components/     # UI components
│       ├── pages/          # Page views
│       ├── hooks/          # Custom React hooks
│       ├── services/       # API client
│       ├── types/          # TypeScript types
│       └── lib/            # Utilities
└── docker-compose.yml      # One-command deployment
```

## Quick Start

### With Docker (recommended)

```bash
docker compose up --build
```

- Frontend: http://localhost:3000
- API: http://localhost:8080
- Database is automatically initialized with schema + seed data

### Manual Setup

**Prerequisites:** Go 1.22+, Node.js 20+, PostgreSQL 16+

#### Database

```bash
createdb memoryplan
psql -d memoryplan -f backend/migrations/001_initial_schema.sql
psql -d memoryplan -f backend/migrations/002_seed_data.sql
```

#### Backend

```bash
cd backend
cp .env.example .env    # edit DATABASE_URL if needed
go run ./cmd/server
```

#### Frontend

```bash
cd frontend
npm install
npm run dev
```

## API Reference

Base URL: `http://localhost:8080/api/v1`

### Authentication

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/auth/register` | Register new user |
| POST | `/auth/login` | Login, returns JWT token |

**Register:**
```json
POST /auth/register
{ "email": "user@example.com", "password": "secret123", "name": "John" }
```

**Login:**
```json
POST /auth/login
{ "email": "user@example.com", "password": "secret123" }
```

Response: `{ "success": true, "data": { "user": {...}, "token": "eyJ..." } }`

### Plans (public read)

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| GET | `/plans` | No | List all active plans |
| GET | `/plans/:id` | No | Get plan by ID or slug |
| POST | `/plans` | Yes | Create plan |
| PUT | `/plans/:id` | Yes | Update plan |
| DELETE | `/plans/:id` | Yes | Delete plan |

### Subscriptions (authenticated)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/subscriptions` | Subscribe to a plan |
| GET | `/subscriptions/current` | Get current active subscription |
| POST | `/subscriptions/cancel` | Cancel current subscription |
| GET | `/subscriptions/history` | List subscription history |

**Subscribe:**
```json
POST /subscriptions
Authorization: Bearer <token>
{ "plan_id": "a0000000-...-000000000002", "billing_cycle": "monthly" }
```

### Quota Usage (authenticated)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/quota/record` | Record feature usage |
| GET | `/quota/usage` | Get current period usage |

**Record Usage:**
```json
POST /quota/record
Authorization: Bearer <token>
{ "feature_key": "api_calls", "delta": 1 }
```

### Webhooks

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/webhooks/payment` | Handle payment callback |

**Payment Webhook:**
```json
POST /webhooks/payment
{
  "event_type": "payment.succeeded",
  "external_id": "sim_xxx",
  "amount": 1900,
  "currency": "USD",
  "user_id": "uuid",
  "plan_id": "uuid"
}
```

## Pricing Tiers

| Feature | Hobby (Free) | Starter ($19/mo) | Pro ($249/mo) | Enterprise |
|---------|-------------|------------------|--------------|------------|
| Memos | 200 | 2,000 | Unlimited | Unlimited |
| API Calls | 500/mo | 10,000/mo | Unlimited | Unlimited |
| Storage | 100 MB | 1 GB | 10 GB | Unlimited |
| Collaborators | 1 | 5 | 20 | Unlimited |
| Custom Domain | - | Yes | Yes | Yes |
| Analytics | - | - | Yes | Yes |
| Priority Support | - | - | Yes | Yes |

## Testing

```bash
cd backend
go test ./...
```

## Tech Stack

- **Backend:** Go 1.22, Gin, PostgreSQL, JWT auth
- **Frontend:** React 18, TypeScript, Tailwind CSS, Vite
- **Infrastructure:** Docker, Docker Compose, Nginx
