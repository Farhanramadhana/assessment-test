# E-Wallet MVP (Go + Gin + PostgreSQL)

A simple e-wallet backend implementing register, top-up, transfer, balance check,
and transaction history, built with a hexagonal (ports & adapters) architecture.

## Features

- Register a user → automatically creates exactly one wallet with a **zero** balance.
- Login → issues a JWT used to call the wallet endpoints.
- Top up own wallet.
- Transfer to another user's wallet — only succeeds if `balance >= amount`.
- Every top-up/transfer attempt is logged in the `transactions` table with a
  `SUCCESS` or `FAILED` status (insufficient balance is logged as `FAILED`, not
  silently rejected).
- Balance check and paginated transaction history.
- All balance-mutating operations run inside a single atomic DB transaction
  (row-level locking via `SELECT ... FOR UPDATE`, fixed lock ordering to avoid
  deadlocks on concurrent opposite-direction transfers).

## Architecture

Hexagonal architecture: business rules in `internal/core` depend only on
interfaces (`port`), never on concrete frameworks/drivers. Adapters implement
those interfaces and are swappable independently.

```mermaid
graph LR
    subgraph Inbound adapter
        HTTP["Gin HTTP handlers<br/>(internal/adapter/http)"]
    end
    subgraph Core (framework-agnostic)
        SVC["Services<br/>AuthService, WalletService<br/>(internal/core/service)"]
        PORT["Ports (interfaces)<br/>UserRepository, WalletRepository,<br/>TransactionRepository, TxManager,<br/>PasswordHasher, TokenGenerator<br/>(internal/core/port)"]
        DOM["Domain entities<br/>(internal/core/domain)"]
    end
    subgraph Outbound adapters
        PG["Postgres repositories + TxManager<br/>(sqlc + pgx)<br/>(internal/adapter/repository/postgres)"]
        SEC["bcrypt + JWT<br/>(internal/adapter/security)"]
    end

    HTTP --> SVC --> PORT
    SVC --> DOM
    PORT -.implements.-> PG
    PORT -.implements.-> SEC
```

Every service dependency is injected as a `port` interface, so `internal/core/service`
is unit-tested entirely with generated mocks (`mockery`) — no database required.

### Project layout

```
cmd/api/main.go                        composition root: config, DB pool, wiring, server start
internal/core/domain/                  plain entities: User, Wallet, Transaction
internal/core/port/                    interfaces (ports)
internal/core/service/                 use cases: AuthService, WalletService
internal/core/service/mocks/           mockery-generated mocks of the ports
internal/adapter/http/                 Gin router, handlers, DTOs, JWT middleware
internal/adapter/repository/postgres/  repository implementations + TxManager (pgx)
internal/adapter/repository/postgres/sqlc/  sqlc-generated typed queries
internal/adapter/security/             bcrypt password hasher, JWT token generator
internal/config/                       env-based configuration
db/migrations/                         golang-migrate SQL migrations
db/queries/                            source .sql for sqlc
docs/                                  swag-generated Swagger spec
```

## ERD

```mermaid
erDiagram
    USERS ||--|| WALLETS : "owns exactly one"
    WALLETS ||--o{ TRANSACTIONS : "sends (from_wallet_id)"
    WALLETS ||--o{ TRANSACTIONS : "receives (to_wallet_id)"

    USERS {
        uuid id PK
        varchar full_name
        varchar email "unique"
        varchar password_hash
        timestamptz created_at
        timestamptz updated_at
    }
    WALLETS {
        uuid id PK
        uuid user_id FK "unique -> users.id"
        bigint balance "default 0, >= 0"
        timestamptz created_at
        timestamptz updated_at
    }
    TRANSACTIONS {
        uuid id PK
        varchar type "TOPUP | TRANSFER"
        varchar status "SUCCESS | FAILED"
        uuid from_wallet_id FK "nullable, null for TOPUP"
        uuid to_wallet_id FK
        bigint amount "> 0"
        varchar failure_reason "nullable"
        timestamptz created_at
    }
```

`balance`/`amount` are `BIGINT` in the smallest currency unit (plain integer
Rupiah) to avoid floating-point rounding issues.

### Atomicity model

A transfer runs entirely inside one Postgres transaction via `port.TxManager`:

1. Resolve both wallets, lock both rows with `SELECT ... FOR UPDATE` in a fixed
   byte order (avoids deadlocks between concurrent transfers in opposite
   directions between the same two wallets).
2. If `balance < amount`: insert a `FAILED` transaction row and **commit** — an
   insufficient-balance attempt is a valid business outcome, not an error, so it
   is always logged.
3. Otherwise: debit sender, credit receiver, insert a `SUCCESS` transaction row,
   commit. Any real failure (e.g. DB connectivity) rolls back everything, since
   nothing was durably logged yet.

## Prerequisites

- Go 1.23+
- Docker (for local PostgreSQL) — or any reachable PostgreSQL 13+
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI
- [sqlc](https://sqlc.dev) CLI (only needed if you change `db/queries` or the schema)
- [swag](https://github.com/swaggo/swag) CLI (only needed if you change API annotations)
- [mockery](https://vektra.github.io/mockery) CLI (only needed if you change a `port` interface)

## Setup & run

```bash
cp .env.example .env        # adjust if needed

make docker-up              # starts Postgres in Docker on localhost:5433
make migrate-up             # applies db/migrations
make run                    # go run ./cmd/api, listens on :8080 by default
```

Open Swagger UI: **http://localhost:8080/swagger/index.html**

### Environment variables

| Variable         | Default                                                              | Description                          |
|------------------|-----------------------------------------------------------------------|---------------------------------------|
| `PORT`           | `8080`                                                                 | HTTP listen port                      |
| `DATABASE_URL`   | `postgres://postgres:postgres@localhost:5433/ewallet?sslmode=disable` | Postgres connection string            |
| `JWT_SECRET`     | `change-me`                                                            | HMAC secret for signing JWTs — **set a real secret outside local dev** |
| `JWT_ACCESS_TTL` | `1h`                                                                   | Access token lifetime (Go duration)   |

> The bundled `docker-compose.yml` maps Postgres to host port **5433** (not 5432)
> to avoid clashing with any Postgres you may already have running locally.

### Regenerating generated code

```bash
make sqlc      # regenerate internal/adapter/repository/postgres/sqlc from db/queries
make mocks     # regenerate internal/core/service/mocks from internal/core/port
make swagger   # regenerate docs/ from the @swag annotations in handlers/main.go
```

## API

All endpoints are under `/api/v1`. Wallet endpoints require `Authorization: Bearer <token>`
from `/auth/login`; the user identity is taken from the token, not from the request body.
Full interactive documentation (with try-it-out) is at `/swagger/index.html`.

| Method | Path                    | Auth | Description                                   |
|--------|-------------------------|------|------------------------------------------------|
| POST   | `/auth/register`        | none | Create user + zero-balance wallet             |
| POST   | `/auth/login`           | none | Verify credentials, issue JWT                 |
| POST   | `/wallet/topup`         | JWT  | Credit own wallet                             |
| POST   | `/wallet/transfer`      | JWT  | Debit own wallet, credit `to_user_id`'s wallet|
| GET    | `/wallet/balance`       | JWT  | Current balance                               |
| GET    | `/wallet/transactions`  | JWT  | Paginated history (`?page=&page_size=`)       |

Error responses: `{"error": {"code": "...", "message": "..."}}` with status
400 (validation), 401 (unauthorized/invalid credentials), 404 (recipient not
found), 409 (email already registered), or 422 (insufficient balance — body is
the logged `FAILED` transaction, not the generic error envelope).

### Example walkthrough

```bash
BASE=http://localhost:8080/api/v1

# 1. Register
curl -s -X POST $BASE/auth/register -H "Content-Type: application/json" \
  -d '{"full_name":"Alice","email":"alice@example.com","password":"secret123"}'
curl -s -X POST $BASE/auth/register -H "Content-Type: application/json" \
  -d '{"full_name":"Bob","email":"bob@example.com","password":"secret123"}'

# 2. Login (grab access_token + Bob's user_id from the responses above)
TOKEN=$(curl -s -X POST $BASE/auth/login -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"secret123"}' | jq -r .access_token)

# 3. Top up
curl -s -X POST $BASE/wallet/topup -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"amount":100000}'

# 4. Transfer
curl -s -X POST $BASE/wallet/transfer -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"to_user_id":"<bobs-user-id>","amount":40000}'

# 5. Balance
curl -s $BASE/wallet/balance -H "Authorization: Bearer $TOKEN"

# 6. History
curl -s "$BASE/wallet/transactions?page=1&page_size=10" -H "Authorization: Bearer $TOKEN"
```

This exact sequence (plus an over-limit transfer attempt asserting a `422` with
a `FAILED` transaction log) was used to manually verify the API end-to-end.

## Testing

```bash
make test    # go test ./... -v
```

`internal/core/service` has table-driven unit tests for both services using
`mockery`-generated mocks for every port (`UserRepository`, `WalletRepository`,
`TransactionRepository`, `TxManager`, `PasswordHasher`, `TokenGenerator`) — no
database needed. Covered cases include: duplicate-email registration, wrong
password, invalid amount, self-transfer, transfer to a non-existent recipient,
successful transfer, and insufficient-balance transfer (asserting the FAILED
log is still produced and the balances are left untouched).
