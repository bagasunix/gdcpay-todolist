# GDCPay Todolist — Task Management API (Multi-User)

Multi-user Task Management REST API built with Go, Fiber v3, GORM, PostgreSQL and Redis.

## Running the project

### With Docker (recommended)

```bash
cp .env.example .env   # edit JWT_SECRET if you want
docker compose up -d --build
curl http://localhost:8080/health
```

This starts Postgres, Redis and the API (port 8080). Migrations and seed data run automatically on API startup.

### Postman

Import [`postman_collection.json`](postman_collection.json) — it covers every endpoint below plus the seeded accounts and team IDs as collection variables. Run "Login (Alice - Engineering)" first to populate `{{access_token}}`, then "Create Task (New Idempotency-Key)" to populate `{{task_id}}`. "Create Task (Retry - Same Idempotency-Key)" reuses the same `Idempotency-Key` on purpose to demonstrate the replay behavior, and "Assign Task (Different Team - Should Fail)" demonstrates the same-team constraint.

### Locally (Go 1.26+, Postgres and Redis running separately)

```bash
cp .env.example .env   # point DB_HOST/REDIS_HOST at your local instances
go run ./cmd/api
```

### Seeded demo accounts

All seeded users share the password `password123`:

| Email | Team |
|---|---|
| alice@example.com | Engineering |
| budi@example.com  | Engineering |
| citra@example.com | Marketing |
| dedi@example.com  | Marketing |

Team IDs (needed for `POST /api/v1/auth/register`): Engineering = `11111111-1111-1111-1111-111111111111`, Marketing = `22222222-2222-2222-2222-222222222222`. Registration links a new user to an existing team; there is no team-creation endpoint, so use one of these two seeded teams (or an existing user's `team_id`).

## Testing

```bash
go test ./...                          # all tests
go test -race ./...                    # with race detector
go test -cover ./...                   # per-package coverage
go test -coverprofile=c.out ./...      # full report, then: go tool cover -func=c.out
```

Tests mirror source layout — `auth_handler_test.go` covers `auth_handler.go`, `task_usecase_test.go` covers `task_usecase.go`, etc. Shared fakes (map-backed repo stubs) live in `fakes_test.go`; error-injecting variants use fn fields for per-test behavior.

## Endpoints

All endpoints below are prefixed with `/api/v1`.

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/auth/register` | — | Register a new user under an existing team |
| POST | `/auth/login` | — | Log in, returns a JWT access token |
| POST | `/auth/logout` | Bearer | Revoke the current session |
| POST | `/tasks` | Bearer | Create a task. Requires `Idempotency-Key` header (UUID) |
| GET | `/tasks` | Bearer | List tasks you own or are assigned to. Query: `status`, `search`, `page`, `limit` |
| GET | `/tasks/:id` | Bearer | Get a single task (owner or assignee only) |
| PUT | `/tasks/:id` | Bearer | Update title/description/status (owner or assignee only) |
| DELETE | `/tasks/:id` | Bearer | Delete a task (owner only) |
| POST | `/tasks/:id/assign` | Bearer | Reassign a task to another user in the same team |
| GET | `/health` | — | Liveness check (not under `/api/v1`) |

`Bearer` endpoints require `Authorization: Bearer <access_token>` from `POST /auth/login`.

Idempotency: send a random UUID as `Idempotency-Key` on `POST /tasks`. Retrying the same request with the same key within 24 hours returns the original response instead of creating a duplicate task — safe even if many retries arrive concurrently.

### Response shape

Successful responses are wrapped with a request id:

```json
{"data": { "...": "..." }, "request_id": "..."}
```

Paginated list responses also carry a `meta` block:

```json
{"data": [...], "meta": {"page":1,"page_size":10,"total":3,"total_pages":1,"has_next":false,"has_prev":false}, "request_id": "..."}
```

Error responses are always JSON:

```json
{"status":"error","code":"VALIDATION_ERROR","message":"validation failed","details":{...},"timestamp":"...","request_id":"..."}
```

`code` is one of the internal error codes (`BAD_REQUEST`, `VALIDATION_ERROR`, `UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `TOO_MANY_REQUESTS`, `INTERNAL_SERVER_ERROR`, `DATABASE_ERROR`, `CACHE_ERROR`, `TIMEOUT`); `details` is only present for validation errors. In production (`APP_ENV=production`) 5xx messages are sanitized and never leak internal error strings.

## Architecture

Clean Architecture in four layers, import direction flowing only inward:

- **`internal/domains`** — entities and repository interfaces. No external dependencies.
- **`internal/application`** — usecases (business logic), DTOs, mappers. Depends only on `domains` and `shared`.
- **`internal/adapters/inbounds/http`** — Fiber handlers, routers, middlewares, HTTP request/response DTOs.
- **`internal/adapters/outbounds`** — GORM persistence (`persistence/`), Redis idempotency store (`cache/`).
- **`internal/infrastructure`** — config, DB/Redis bootstrap, logging, server wiring. The only layer allowed to import everything.
- **`shared`** — cross-cutting `errors`, `constants`, `helpers`. Imports nothing internal.

**Idempotency** (`POST /tasks`): a single Redis-backed repository does double duty. `TryLock`/`Unlock` (`SETNX`/`DEL`, short TTL) serialize concurrent requests sharing an `Idempotency-Key`; `Cache`/`Lookup` store/read the actual response under a separate key with a 24-hour TTL — that's the durable side of the 24-hour window, no Postgres table involved. A losing goroutine polls the cached response instead of erroring, so every concurrent duplicate observes the same successful response while only one row is ever inserted into `tasks`.

**Task assignment** (`POST /tasks/:id/assign`): runs inside one GORM database transaction — row-lock the task (`SELECT ... FOR UPDATE`), verify the new assignee is on the same team, update `tasks.assignee_id`, and insert a `task_logs` audit row, all atomically. If any step fails, the whole transaction rolls back — including the assignee update. The notification step is mocked as a single log line emitted after the transaction commits; there's no queue or outbox table to fail independently.

**Errors & logging**: a single Fiber `ErrorHandler` (`internal/infrastructure/server/fiber.go`) is the only place that formats error responses — every handler just returns an `*errors.AppError` (or lets a real error/panic propagate) and the handler formats `{status, code, message, timestamp}` consistently, hiding internal details in production. Every request produces one structured JSON log line (`request_id`, `method`, `path`, `status`, `latency_ms`) at INFO/WARN/ERROR depending on status code.

**Rate limiting**: `/api/v1/auth/*` is guarded by `PublicRateLimit` — a Redis token bucket (`RATE_PUBLIC_RATE`/`RATE_PUBLIC_BURST` per IP) plus a sliding-window abuse check that temporarily blocks an IP once it's blown well past its budget. `/api/v1/tasks/*` is guarded by `ClientRateLimit` — a per-user sliding window (`RATE_AGENT_LIMIT` requests per `RATE_AGENT_WINDOW`), keyed off the JWT claims `AuthMiddleware` already put in context. Both fall back to an in-process limiter if Redis is unreachable, so a Redis outage degrades rate limiting instead of removing it. Exceeding a limit returns `429` with code `TOO_MANY_REQUESTS`.

**Sessions**: `POST /auth/login` writes the JWT's `jti` claim to Redis (key TTL = token expiry), so the JWT alone isn't enough to stay authenticated — `ValidateToken` also checks that its session is still present. `POST /auth/logout` deletes that key, which immediately invalidates the token everywhere even though it hasn't expired yet. Without this, a JWT would stay valid until it naturally expires with no way to revoke it early.

## Manual verification (needs a running Postgres/Redis)

1. `docker compose up -d --build`, then `POST /api/v1/auth/login` with `alice@example.com` / `password123`, save the token.
2. `POST /api/v1/tasks` twice with the same `Idempotency-Key` header — second response should be identical to the first and `SELECT count(*) FROM tasks` should show only one new row.
3. `POST /api/v1/tasks/:id/assign` with `assignee_id` = `budi@example.com`'s user ID (same team as Alice) — should succeed, `task_logs` should gain one row, and `docker compose logs api` should show the mocked "notification sent" log line.
4. Retry step 3 with an assignee from the Marketing team (citra/dedi) — should fail with `400 BAD_REQUEST` and no `task_logs` row should be inserted, and the task's `assignee_id` must be unchanged.
5. `GET /api/v1/tasks?status=pending&search=report&page=1&limit=5` — confirm filtering, search and pagination all apply together.
6. `POST /api/v1/auth/logout` with Alice's token, then retry `GET /api/v1/tasks` with the same token — should now fail with `401 UNAUTHORIZED` even though the JWT itself hasn't expired.
