# Inventory Management API

A RESTful backend server for managing an inventory of items, built with **Go**, **Gin**, **GORM**, and **PostgreSQL**. Includes UUID primary keys, automatic database migration and seeding, pagination (`limit`/`offset` and `page`), sorting, filtering, per-client token-bucket rate limiting, and interactive **Swagger UI** documentation.

## Features

- **CRUD Operations** on `/inventory` and `/inventory/:id`:
  - List inventory items (`GET /inventory`)
  - Retrieve a single item by UUID (`GET /inventory/:id`)
  - Create a new item (`POST /inventory`)
  - Update an existing item (`PUT /inventory/:id` and `PATCH /inventory/:id`)
  - Delete an item (`DELETE /inventory/:id`)
- **UUID Primary Keys**: Every item uses a unique `uuid` string generated via `github.com/google/uuid`.
- **Pagination**: Supports both `limit` + `offset` and `page` + `limit` query parameters with pagination metadata (`total`, `limit`, `offset`, `page`, `total_pages`).
- **Sorting & Filtering**:
  - Sort by `name`, `stock`, or `price` in `asc` or `desc` order (`sort` / `sort_by` and `order`).
  - Filter by partial case-insensitive item `name` and minimum stock threshold `min_stock`.
- **Rate Limiting**: Gin middleware using a per-client-IP token bucket (`1` request/second, burst capacity `5`), returning `429 Too Many Requests` when exceeded.
- **Swagger Documentation**: Auto-generated OpenAPI spec served at `/swagger/index.html`.

## Project Structure

```text
.
├── main.go                           # Server entrypoint & Swagger metadata
├── docs/                             # Generated Swagger/OpenAPI files
├── internal/
│   ├── database/database.go          # PostgreSQL connection, AutoMigrate, and 20-item seed
│   ├── handlers/inventory.go         # Separate Gin handlers for each CRUD endpoint
│   ├── middleware/ratelimit.go       # Per-client token bucket rate limiter middleware
│   ├── models/item.go                # Item GORM model & request/response DTOs
│   └── router/router.go              # Gin router, middleware registration, & routes
├── go.mod
└── README.md
```

## Prerequisites

- **Go** 1.23+ (tested with Go 1.27)
- **PostgreSQL** 14+ running locally

## PostgreSQL Setup

By default, the server connects to PostgreSQL on `localhost:5432` using:
- **User**: `postgres`
- **Password**: `postgres`
- **Database**: `inventory_management`

1. Ensure PostgreSQL is running locally (for example, via Homebrew):

```bash
brew services start postgresql@14
```

2. Ensure the `postgres` role exists with password `postgres`, and create the `inventory_management` database (note: if `inventory_management` does not exist yet, the server will also create it automatically on startup when connecting with the default configuration):

```bash
psql -U postgres -h localhost -c "ALTER USER postgres WITH PASSWORD 'postgres';"
psql -U postgres -h localhost -c "CREATE DATABASE inventory_management;"
```

### Environment Variables (Optional)

Copy `.env.example` to `.env` if you want to customize configuration via a local `.env` file (loaded automatically on startup):

```bash
cp .env.example .env
```

You can override the default database connection or server port using environment variables:

| Variable       | Default                | Description                              |
| -------------- | ---------------------- | ---------------------------------------- |
| `DATABASE_URL` | *(unset)*              | Full PostgreSQL DSN/URL (overrides `DB_*`) |
| `DB_HOST`      | `localhost`            | PostgreSQL host                          |
| `DB_PORT`      | `5432`                 | PostgreSQL port                          |
| `DB_USER`      | `postgres`             | PostgreSQL username                      |
| `DB_PASSWORD`  | `postgres`             | PostgreSQL password                      |
| `DB_NAME`      | `inventory_management` | PostgreSQL database name                 |
| `DB_SSLMODE`   | `disable`              | PostgreSQL SSL mode                      |
| `DB_TIMEZONE`  | `UTC`                  | PostgreSQL session time zone             |
| `PORT`         | `8080`                 | HTTP server listen port                  |

## Installation & Launch

1. Install/tidy Go dependencies:

```bash
go mod tidy
```

2. Run the server:

```bash
go run main.go
```

On startup, the server will:
- Connect to PostgreSQL
- Auto-migrate the `items` table
- Seed 20 sample inventory items if the table is empty
- Listen on `http://localhost:8080`

## Swagger API Docs

Once the server is running, open Swagger UI in your browser:

```text
http://localhost:8080/swagger/index.html
```

To regenerate Swagger docs after changing handler annotations:

```bash
swag init -g main.go -o docs
```

## API Endpoints & Examples

### 1. List All Items (`GET /inventory`)

Supports query parameters:
- `limit` (int, `1`-`100`, default `10`)
- `offset` (int, `>= 0`, default `0`)
- `page` (int, `>= 1`, used when `offset` is omitted)
- `name` (string, case-insensitive partial match)
- `min_stock` (int, `>= 0`)
- `sort` or `sort_by` (`name`, `stock`, `price`)
- `order` (`asc`, `desc`, default `asc`)

```bash
curl "http://localhost:8080/inventory?limit=5&offset=0&min_stock=10&sort=price&order=desc"
```

### 2. Get Single Item (`GET /inventory/:id`)

```bash
curl "http://localhost:8080/inventory/<ITEM_UUID>"
```

### 3. Create Item (`POST /inventory`)

```bash
curl -X POST "http://localhost:8080/inventory" \
  -H "Content-Type: application/json" \
  -d '{"name": "Mechanical Keyboard", "stock": 25, "price": 129.99}'
```

### 4. Update Item (`PUT /inventory/:id` or `PATCH /inventory/:id`)

```bash
curl -X PUT "http://localhost:8080/inventory/<ITEM_UUID>" \
  -H "Content-Type: application/json" \
  -d '{"name": "Mechanical Keyboard Pro", "stock": 30, "price": 149.99}'
```

### 5. Delete Item (`DELETE /inventory/:id`)

```bash
curl -X DELETE "http://localhost:8080/inventory/<ITEM_UUID>"
```

### 6. Rate Limiting Check

Sending more than 5 rapid requests within 1 second from the same client returns `429 Too Many Requests`:

```bash
for i in {1..7}; do
  curl -s -o /dev/null -w "%{http_code}\n" "http://localhost:8080/inventory"
done
```

## Running Tests

```bash
go test -v -race ./...
```
