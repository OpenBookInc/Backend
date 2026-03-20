# App Server

Client-facing REST + WebSocket server for the OpenBook platform. Sits in front of the matching engine gateway, serving the iOS client.

## How to Run

```bash
cd app-server
cp .env.example .env  # fill in values
go run ./cmd/server/
```

## Architecture

```
iOS Client
  ├── REST (HTTP/JSON) ─── request/response (markets, reference data, config)
  └── WebSocket ────────── real-time push (order updates, market changes)
         ↓
    App Server (this module)
         ├── PostgreSQL (read markets, games, teams, players)
         └── gRPC → Matching Engine Gateway (order forwarding, stubbed)
```

## Package Responsibilities

| Package | Responsibility |
|---|---|
| `cmd/server/` | Entry point — config, DB, router, startup |
| `internal/config/` | Load environment variables into typed Config struct |
| `internal/auth/` | Supabase JWT validation middleware |
| `internal/handler/` | HTTP request handlers (REST endpoints) |
| `internal/ws/` | WebSocket connection management (Hub/Client pattern) |
| `internal/store/` | Database queries (pgx) |

## Dependency Rules

- `handler/` → `store/`, `auth/` (handlers query DB and read user context)
- `ws/` → `auth/` (WebSocket validates JWT on upgrade)
- `store/` → pgx only (no handler, no auth)
- `config/` → standalone (no other internal packages)
- `auth/` → standalone (no other internal packages)
- `cmd/server/` → all packages (orchestration only)

## Authentication Flow

1. iOS client calls `GET /api/v1/config` (no auth) to get Supabase project URL + anon key
2. iOS client authenticates directly with Supabase
3. iOS client sends `Authorization: Bearer <supabase-jwt>` on REST requests
4. iOS client sends `?token=<supabase-jwt>` on WebSocket upgrade
5. Server validates JWT signature using `SUPABASE_JWT_SECRET` (HS256)

## REST Endpoints

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/health` | No | Health check |
| GET | `/api/v1/config` | No | Supabase project info for client bootstrap |
| GET | `/api/v1/reference-data?league={nba\|nfl}` | Yes | Teams, today's games, players for a league |
| GET | `/api/v1/games/{gameId}/markets` | Yes | Available prop markets for a game |
| GET | `/ws` | Yes (query param) | WebSocket upgrade for real-time push |

## Environment Variables

| Variable | Required | Description |
|---|---|---|
| `PG_HOST` | Yes | PostgreSQL host |
| `PG_PORT` | Yes | PostgreSQL port |
| `PG_DATABASE` | Yes | PostgreSQL database name |
| `PG_USER` | Yes | PostgreSQL user |
| `PG_PASSWORD` | Yes | PostgreSQL password |
| `PG_KEY_PATH` | Yes | Path to SSL certificate (empty string for local dev without TLS) |
| `SUPABASE_JWT_SECRET` | Yes | Supabase project JWT secret (HS256) |
| `SUPABASE_URL` | Yes | Supabase project URL |
| `SUPABASE_PUBLISHABLE_KEY` | Yes | Supabase public publishable key |
| `CORS_ALLOWED_ORIGINS` | Yes | Comma-separated list of allowed origins (e.g., `http://localhost:8081`) |
| `APP_SERVER_PORT` | Yes | Server port |

## Backend-Tester Design Patterns

### Linked Data Dropdowns (cross-endpoint data flow)

The backend-tester uses a `linkedData` global store (`app.js`) to pass data between endpoints. When one endpoint returns results, parsed items are stored as `{label, value}` arrays in `linkedData[key]`, then used to populate `<select>` dropdowns that auto-fill input fields for other endpoints.

**How it works:**
1. An endpoint handler parses its response and calls `mergeLinkedData(key, items)` to append `{label, value}` items, deduplicating by `value` (UUID)
2. `populateLinkedDropdown(selectId, storeKey, targetInputId)` fills a `<select>` from the store and wires `onchange` to write the selected value into the target `<input>`
3. The target input remains manually editable
4. Data accumulates across repeated calls — calling the same endpoint multiple times appends new items without duplicates

**When adding a new cross-endpoint dropdown:**
1. In the source endpoint's handler, build `{label, value}` items from the response and call `mergeLinkedData(key, items)` to append with dedup
2. Add a `<select>` element in the HTML next to the target input
3. Call `populateLinkedDropdown()` to wire them together
4. Use `clearLinkedDropdown()` if the source data should reset
