# Backend — Architektur (MVP)

> **Doc-Index:** [README.md](./README.md) · **Systemkontext:** [architecture.md](./architecture.md) · **API:** [api/openapi.yaml](./api/openapi.yaml) · **Frontend:** [frontend.md](./frontend.md)

Dieses Dokument ist **kanonisch für Backend-Stack, Modulgrenzen und Implementierungsregeln**.

---

## 1. Entscheidung

| Aspekt | Wahl |
|--------|------|
| Sprache | **Go** 1.22+ |
| HTTP-Framework | **Fiber** v2 |
| API-Vertrag | **OpenAPI 3.0** → `oapi-codegen` |
| Datenbank | **SQLite** (WAL), Zugriff via **sqlc** |
| Auth | JWT (HttpOnly Cookie) + argon2id |
| Docker | Official SDK + `docker compose` CLI |
| Metriken | `shirou/gopsutil/v4` |
| Realtime | SSE (Fiber), WebSocket nur Terminal |

**Architektur-Stil:** Modularer Monolith — ein Prozess, ein Binary, klare Package-Grenzen. Kein Microservice-Split im MVP.

---

## 2. Warum Go + Fiber

| Anforderung | Go |
|-------------|-----|
| Docker-Socket, Subprocess (`compose up`) | Sehr gut |
| SSE + WebSocket (Terminal PTY) | Fiber native |
| Single-VPS-Binary (~20–40 MB) | Ideal |
| OpenAPI-first (`oapi-codegen`) | Erprobt (CasaOS nutzt Echo — wir vermeiden deren Struktur) |
| Langzeit-Wartung auf VPS | Statisch typisiert, geringer RAM |

Alternativen (bewusst nicht gewählt): Rust/Axum (langsameres MVP), TypeScript/Bun (Runtime-Overlap mit Nuxt), Python/FastAPI (schwächer bei Long-Running Jobs).

---

## 3. Schichtenmodell

```mermaid
flowchart TB
    subgraph transport [Transport]
        HTTP[Fiber Router]
        MW[Middleware]
        OAPI[oapi-codegen Handler]
        SSEHub[SSE Hub]
        WSTerm[Terminal WS]
    end

    subgraph application [Application Services]
        AuthSvc[auth.Service]
        CatalogSvc[catalog.Service]
        StackSvc[stacks.Service]
        JobSvc[jobs.Service]
        DockerSvc[docker.Service]
        MetricsSvc[metrics.Service]
        TermSvc[terminal.Service]
        SettingsSvc[settings.Service]
    end

    subgraph infra [Infrastructure]
        SQL[(SQLite via sqlc)]
        FS["/data/stacks/"]
        DClient[Docker Client]
        Compose[compose runner]
        EventBus[realtime Event Bus]
        Worker[Job Worker]
    end

    HTTP --> MW --> OAPI
    OAPI --> application
    SSEHub --> EventBus
    WSTerm --> TermSvc
    application --> infra
    Worker --> Compose
    Worker --> DClient
    Worker --> FS
    Worker --> EventBus
```

### Regeln

1. **HTTP-Handler** sind dünn: Validierung (OpenAPI) → Service-Aufruf → Response-Mapping.
2. **Services** enthalten Use-Case-Logik; kennen keine Fiber-Typen.
3. **`internal/api`** enthält Fiber, Middleware, SSE/WS-Routing — **keine** Domänenlogik.
4. **Infrastructure** (`store`, `docker`, Dateisystem) implementiert Persistenz und externe Systeme.
5. **Kein Zirkelimport:** `internal/api` importiert Services; Services importieren nie `api`.

---

## 4. Verzeichnisstruktur (konsolidiert)

```
backend/
├── cmd/server/main.go              # Einstieg: Config, Migrate, Fiber
├── api/openapi.yaml                → symlink ../../api/openapi.yaml
├── catalog/
│   ├── apps/immich.yaml            # Statische Katalog-Templates
│   └── assets/icons/               # SVG/PNG für /catalog/assets/*
├── sql/
│   ├── schema.sql                  # Kanonisch für sqlc
│   ├── queries/                    # users, settings, stacks, jobs, sessions
│   └── migrations/                 # 001–005 up/down
│       ├── 001_users.up.sql
│       ├── 002_settings.up.sql
│       ├── 003_stacks.up.sql
│       ├── 004_jobs.up.sql
│       └── 005_sessions.up.sql
├── internal/
│   ├── api/                        # Fiber, Middleware, Handler, SSE, WS
│   ├── auth/                       # JWT, argon2id, Setup (Bootstrap)
│   ├── settings/
│   ├── catalog/                    # YAML-Parser (liest catalog/apps/)
│   ├── stacks/                     # CRUD + Compose-Lifecycle
│   ├── traefik/                    # Label-Generator
│   ├── docker/                     # Docker-Client-Wrapper
│   ├── jobs/                       # Async Pipeline + Worker
│   ├── metrics/                    # gopsutil
│   ├── terminal/                   # PTY-WebSocket
│   ├── realtime/                   # SSE-Broadcast (Event Bus)
│   ├── store/                      # sqlc-generierter Code
│   │   └── migrate/                # Migration-Runner
│   └── config/                     # STACKOS_* Umgebungsvariablen
├── gen/api/                        # oapi-codegen Output (Phase 0b)
├── go.mod
├── sqlc.yaml
├── Makefile                        # build, run, sqlc, test
└── Dockerfile                      # Multi-stage alpine
```

Frontend bleibt separat unter `frontend/` (Nuxt SPA).

---

## 5. Module (Verantwortlichkeiten)

| Modul | Package | Aufgaben |
|-------|---------|----------|
| **api** | `internal/api` | Fiber-App, Middleware, oapi-Handler, RFC 7807, SSE/WS-Routing |
| **auth** | `internal/auth` | Setup, Login, JWT, Refresh, Passwort-Hash, Sessions |
| **settings** | `internal/settings` | Globale Panel-Konfiguration (`main_domain`, …) |
| **catalog** | `internal/catalog` | YAML-Katalog laden, Featured sortieren, Assets servieren |
| **stacks** | `internal/stacks` | CRUD, Subdomain-Kollision, Compose schreiben, Status |
| **traefik** | `internal/traefik` | Label-Generator, reservierte Subdomains |
| **jobs** | `internal/jobs` | Queue, Phasen, Fortschritt, Worker-Goroutine |
| **docker** | `internal/docker` | Container list/inspect/logs/actions |
| **metrics** | `internal/metrics` | Host CPU/RAM/Disk (`cpu_percent` 0–100) |
| **terminal** | `internal/terminal` | Kurzlebiges Token, WS attach/exec |
| **realtime** | `internal/realtime` | In-Memory Pub/Sub → SSE |
| **store** | `internal/store` | sqlc-Repositories |
| **config** | `internal/config` | Env, Pfade, Defaults |

`domain/` (Entities + Repository-Interfaces) optional ab Phase 1, wenn Services wachsen.

---

## 6. Kern-Flows

### 6.1 Stack installieren

```
POST /stacks
  → stacks.Service.Create()
      → subdomain validieren (Regex, reserviert, unique)
      → Katalog-Template laden + env mergen
      → compose.yml + .env + metadata.json nach /data/stacks/{slug}/
      → traefik.InjectLabels()
      → Stack-Row (status=pending) + Job (queued) in SQLite
      → jobs.Enqueue(worker)
  → 202 { stack, job }

Worker:
  validating → writing_files → pulling_images → creating → waiting_healthy → done
  → realtime.Publish("job.updated", job)
  → realtime.Publish("stack.updated", stack)
```

### 6.2 Env / Redeploy

```
PATCH /stacks/{id}  (redeploy: false) → 200 Stack
PATCH /stacks/{id}  (redeploy: true)  → 202 Job
```

### 6.3 Metriken

```
gopsutil → cpu_percent = min(100, avgCoreUsage)
         → cpu_cores = NumCPU
Ticker (5s) → realtime.Publish("metrics.host", HostMetrics)
```

---

## 7. Datenpersistenz

### SQLite (sqlc)

Tabellen: `users`, `sessions`, `settings`, `stacks`, `jobs`, `schema_migrations`.

- WAL-Mode, `busy_timeout=5000` (modernc.org/sqlite, kein CGO)
- Migrationen: `sql/migrations/*.up.sql`, Runner in `internal/store/migrate`
- Queries: `sql/queries/*.sql` → `make sqlc`

### Dateisystem

```
/data/
├── stackos.db
└── stacks/{slug}/
    ├── compose.yml
    ├── compose.src.yml   # optional (custom)
    ├── .env
    └── metadata.json
```

---

## 8. HTTP & Middleware

Reihenfolge (Fiber):

1. Recover → Request-ID → Logger
2. CORS (Panel-Origin) — Phase 0b
3. `GET /health`, `GET /openapi.json` — ohne Auth
4. Auth-Middleware (JWT Cookie / Bearer)
5. oapi-codegen Handler

**Fehler:** RFC 7807. Validierung → `422` + `ValidationProblem.errors[]`.

**OpenAPI:** Laufzeit aus `api/openapi.yaml` (Symlink) → `GET /api/v1/openapi.json`.

---

## 9. Realtime

| Kanal | Transport | Package |
|-------|-----------|---------|
| `/events` | SSE | `internal/realtime` |
| `/jobs/{id}/events` | SSE | `internal/api` + `realtime` |
| `/metrics/host/stream` | SSE | `internal/metrics` |
| `/ws/terminal` | WebSocket | `internal/terminal` |

---

## 10. Docker-Anbindung

| Operation | Methode |
|-----------|---------|
| Container listen/inspect | Docker SDK |
| Stack deploy | `docker compose up -d` via `os/exec` |
| Logs follow | SDK → SSE |
| Terminal | SDK attach/exec → WebSocket |

---

## 11. Code-Generierung

```makefile
sqlc:
	sqlc generate

openapi:
	oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml

build:
	go build -o bin/stackos ./cmd/server
```

---

## 12. Konfiguration

| Variable | Default | Beschreibung |
|----------|---------|--------------|
| `STACKOS_DATA_DIR` | `/data` | DB + Stacks |
| `STACKOS_BIND` | `:8080` | Listen-Adresse |
| `STACKOS_OPENAPI_PATH` | `api/openapi.yaml` | Spec für `/openapi.json` |
| `STACKOS_MIGRATIONS_DIR` | `sql/migrations` | SQL-Migrationen |
| `STACKOS_CATALOG_DIR` | `catalog` | Katalog-Root |
| `DOCKER_HOST` | — | Phase 1 (Docker-Client) |

Panel-Settings (`main_domain`, …) in DB-Tabelle `settings` nach Setup.

---

## 13. Lokale Entwicklung

```bash
cd backend
make build
STACKOS_DATA_DIR=./.data make run

curl http://127.0.0.1:8080/api/v1/health
curl http://127.0.0.1:8080/api/v1/openapi.json | head
make sqlc    # nach Schema/Query-Änderungen
```

---

## 14. MVP-Implementierungsreihenfolge

### Phase 0 — Foundation ✅

- [x] `go mod`, Verzeichnisstruktur, Makefile, Dockerfile
- [x] `sql/schema.sql` + Migrationen 001–005
- [x] `sqlc.yaml` + Queries + `internal/store`
- [x] `internal/config`
- [x] `cmd/server/main.go` — Migrate + Fiber
- [x] `GET /health`, `GET /openapi.json`
- [x] oapi-codegen + strict Handler
- [x] Auth (Setup + Login + JWT + Refresh + Logout)
- [x] Problem+JSON Helpers, 422/401/409 Responses
- [ ] Docker list containers

### Phase 1

- [ ] Catalog loader + assets route
- [ ] Stack create + Job worker + compose up
- [ ] Traefik label injection
- [ ] SSE `/events`
- [ ] Metrics snapshot + stream

### Phase 2

- [ ] Terminal WebSocket
- [ ] Container logs stream
- [ ] External apps detection
- [ ] Settings PATCH

---

## 15. Abgrenzung zu CasaOS

| CasaOS (alt) | StackOS (neu) |
|--------------|---------------|
| Echo + verflochtene Routes | Fiber + oapi-codegen |
| Gateway-Registrierung | Traefik-Labels bei Deploy |
| Message Bus | `internal/realtime` |
| Monolith ohne Grenzen | Modularer Monolith |

---

## 16. Zusammenfassung

**Go + Fiber + oapi-codegen + sqlc + SQLite** — modularer Monolith. Phase 0b erledigt: strict Handler für alle OpenAPI-Routen, Auth (Setup/Login/Refresh/Logout/JWT-Cookies), Problem+JSON. Nächster Schritt: **Docker list containers** (Phase 0 Rest) bzw. **Catalog + Jobs** (Phase 1).
