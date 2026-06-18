# ainyx-backend

A REST API for managing users, built with Go. It exposes CRUD endpoints over HTTP, persists data to PostgreSQL, and is fully containerized.

---

## What it does

The server accepts JSON requests and manages a `users` table in PostgreSQL. Each user has a name and a date of birth. The API calculates and returns a user's current age on read endpoints.

### Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /health | Health check, returns `{"status":"ok"}` |
| POST | /users | Create a user |
| GET | /users | List users (paginated) |
| GET | /users/:id | Get a single user by ID |
| PUT | /users/:id | Update a user |
| DELETE | /users/:id | Delete a user |

### Request and response shapes

**POST /users** and **PUT /users/:id** — request body:
```json
{
  "name": "Jane Doe",
  "dob": "1995-08-14"
}
```

**POST /users** and **PUT /users/:id** — response:
```json
{
  "id": 1,
  "name": "Jane Doe",
  "dob": "1995-08-14"
}
```

**GET /users/:id** and **GET /users** — response includes calculated age:
```json
{
  "id": 1,
  "name": "Jane Doe",
  "dob": "1995-08-14",
  "age": 30
}
```

**GET /users** accepts optional query params:
- `page` — page number, defaults to 1
- `limit` — results per page, defaults to 10, max 100

**GET /users** response:
```json
{
  "data": [...],
  "page": 1,
  "limit": 10,
  "total": 42,
  "total_pages": 5
}
```

All errors return:
```json
{
  "error": "description of what went wrong"
}
```

---

## How to run

**Single command — runs the database and the API together:**

```sh
docker compose up
```

That is all that is required. Docker Compose pulls a Postgres 16 image, runs the migration that creates the `users` table, builds the Go binary inside a multi-stage Docker image, and starts the server on port `3000`.

To run in the background:

```sh
docker compose up -d
```

To stop everything and remove containers:

```sh
docker compose down
```

To also delete the database volume (all data):

```sh
docker compose down -v
```

---

## Running locally without Docker

If you have Go 1.22+ and a running PostgreSQL instance:

```sh
cp .env.example .env
# Edit .env with your database credentials

go mod download
go run ./cmd/server
```

---

## Project structure

```
.
├── cmd/server/main.go          # Entry point — wires everything together and starts the server
├── config/config.go            # Reads environment variables, builds the DB connection string
├── db/
│   ├── migrations/             # SQL migration files (run automatically by Docker on first boot)
│   ├── queries/users.sql       # Raw SQL queries used by SQLC to generate type-safe Go code
│   └── sqlc/                   # Auto-generated Go code from SQLC — do not edit by hand
├── internal/
│   ├── handler/user_handler.go # HTTP layer — parses requests, calls service, writes responses
│   ├── logger/logger.go        # Initializes a global Zap structured logger
│   ├── middleware/middleware.go # Request ID injection and HTTP request logging
│   ├── models/models.go        # Request and response structs used across layers
│   ├── repository/             # Database access layer — wraps SQLC queries
│   ├── routes/routes.go        # Registers all routes and middleware on the Fiber app
│   └── service/user_service.go # Business logic — age calculation, validation, pagination
├── Dockerfile                  # Multi-stage build: Go builder + minimal Alpine runtime image
├── docker-compose.yml          # Defines the `db` (Postgres) and `app` (Go server) services
└── sqlc.yaml                   # SQLC configuration — points at queries and migrations
```

---

## Architecture

The codebase follows a layered architecture where each layer has one responsibility and depends only on the layer below it.

```
HTTP Request
    |
    v
Handler          — validates input, parses JSON, writes HTTP response
    |
    v
Service          — business logic (age calculation, pagination math, date parsing)
    |
    v
Repository       — database operations, wraps SQLC-generated code
    |
    v
SQLC / Postgres  — type-safe SQL execution against PostgreSQL
```

Each layer is injected into the one above it in `main.go`, which makes individual components testable in isolation without a real database.

---

## Key dependencies

| Package | Purpose |
|---------|---------|
| `gofiber/fiber/v2` | HTTP framework — fast, Express-style routing |
| `jackc/pgx/v5` | PostgreSQL driver |
| `sqlc` | Generates type-safe Go from raw SQL |
| `joho/godotenv` | Loads `.env` file for local development |
| `go.uber.org/zap` | Structured JSON logging |
| `go-playground/validator/v10` | Struct validation via struct tags |
| `google/uuid` | Generates unique request IDs for tracing |

---

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `postgres` | Database user |
| `DB_PASSWORD` | `postgres` | Database password |
| `DB_NAME` | `ainyx` | Database name |
| `SERVER_PORT` | `3000` | Port the HTTP server listens on |

When running with Docker Compose, these are set automatically via the `docker-compose.yml` environment block. For local development, copy `.env.example` to `.env` and adjust as needed.
