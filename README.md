# 🐹 User Profile Service --- Go + Gin + Swagger + PostgreSQL (GORM)

A starter template for building REST APIs in Go using **Gin**, **Swag
(Swagger UI)** and **PostgreSQL** via **GORM**. This variation assumes
an **external Postgres instance** (you provide
DBHOST/DBUSER/DBPASS/DBNAME/DBPORT).

------------------------------------------------------------------------

## Environment variables (required)

Set these in your environment or launch config (no `.env` loader
required by this template):

    DBHOST=your.postgres.host
    DBPORT=5432
    DBUSER=postgres
    DBPASS=secret
    DBNAME=user_service
    APP_PORT=8080

------------------------------------------------------------------------

## Run (connect to external Postgres)

1.  Install dependencies:

``` bash
go mod tidy
```

2.  Generate swagger docs (if you updated comments):

``` bash
swag init -g cmd/server/main.go -o api/docs
```

3.  Start:

``` bash
export DBHOST=...   # or set in your service environment
export DBUSER=...
export DBPASS=...
export DBNAME=...
export DBPORT=5432
export APP_PORT=8080

go run ./cmd/server
```

The app will auto-migrate the `users` table via GORM on startup.

------------------------------------------------------------------------

## Endpoints

-   `GET /` - landing
-   `GET /healthz` - health check
-   `POST /users` - create user
-   `GET /users` - list users
-   `GET /users/:id` - get user

------------------------------------------------------------------------

## Notes for developers

-   The template uses GORM `AutoMigrate` --- for production consider a
    more controlled migration strategy (e.g., `golang-migrate`) and
    explicit versioning.
-   Replace `sslmode=disable` with proper TLS settings for production DB
    connections.
-   Consider injecting a repository abstraction for easier testing and
    to keep handlers thin.
-   Add connection pooling and monitoring (PG stats, Prometheus, etc.)
    for production readiness.
