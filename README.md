# Semplapipak TikTok Shop Operations

Full-stack operations app for agencies managing multiple TikTok Shop clients. It tracks client shops, products, warehouses, inventory, synced orders, sync jobs, and dashboard totals.

## Stack

- Backend: Go, Gin, GORM, PostgreSQL
- Frontend: React 19.2.6, TypeScript, Vite, TanStack Router, TanStack Query, TanStack Form, TanStack Table
- Auth: HTTP-only JWT session cookie
- Local database: Docker Compose PostgreSQL

React 19.2.6 was selected after checking current package metadata on May 26, 2026.

## Setup

1. Start PostgreSQL:

   ```bash
   make db-up
   ```

2. Configure backend:

   ```bash
   cp backend/.env.example backend/.env
   ```

   Set `JWT_SECRET` to a unique random value with at least 32 characters.

3. Configure frontend:

   ```bash
   cp frontend/.env.example frontend/.env
   ```

4. Install dependencies:

   ```bash
   cd backend && go mod tidy
   cd ../frontend && npm install
   ```

5. Run the backend:

   ```bash
   cd backend && set -a && source .env && set +a && go run ./cmd/server
   ```

   To create a local default login on startup, set these in `backend/.env` before starting the backend:

   ```bash
   SEED_DEFAULT_USER=true
   SEED_USER_EMAIL=owner@example.com
   SEED_USER_NAME=Owner
   SEED_USER_PASSWORD=secure-password-123
   ```

   The seed is idempotent and is blocked when `APP_ENV=production`.

6. Run the frontend:

   ```bash
   cd frontend && npm run dev
   ```

The API is versioned under `http://localhost:8080/api/v1`. The frontend defaults to `http://localhost:5173`.

## Core API

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/logout`
- `GET /api/v1/auth/me`
- `GET /api/v1/dashboard`
- `GET|POST /api/v1/clients`
- `GET|POST /api/v1/products`
- `GET|POST /api/v1/warehouses`
- `GET|POST /api/v1/inventory`
- `GET /api/v1/orders`
- `POST /api/v1/orders/sync`
- `GET|POST /api/v1/sync-jobs`

## Tests And Builds

```bash
make backend-test
make frontend-test
make frontend-build
```

## Security Notes

- Secrets are read from environment variables only.
- The session token is stored in an HTTP-only cookie, not browser local storage.
- CORS is configured from `CORS_ALLOWED_ORIGINS` and cannot be `*` in production.
- Sensitive auth endpoints are rate limited.
- Request bodies are size limited.
- API errors use stable codes and avoid exposing database internals.
- Passwords are hashed with bcrypt.
- GORM is used for database access and parameterized queries.

## Production Notes

- Use HTTPS and set `APP_ENV=production`, `COOKIE_SECURE=true`, and exact production CORS origins.
- Replace local `AutoMigrate` with reviewed versioned migrations before production rollout.
- Use managed PostgreSQL or a hardened database deployment with backups.
- Set database pool values based on production PostgreSQL limits.
- Serve the frontend build from a static host or CDN and point `VITE_API_BASE_URL` to the production API.

## Assumptions

- TikTok Shop integration is represented as sync jobs and order/product/inventory endpoints; real TikTok OAuth/API credentials are intentionally not hardcoded.
- Agencies log in as manager users. Admin role support exists in the model and middleware, but no separate admin UI is included yet.
- Forecasting is modeled in the database and can be expanded once historical order volume and replenishment rules are confirmed.
