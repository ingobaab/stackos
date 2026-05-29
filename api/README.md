# StackOS API

| Datei | Zweck |
|-------|--------|
| [openapi.yaml](./openapi.yaml) | MVP OpenAPI 3.0.3 — **kanonisch für Implementierung** |
| [architecture.md](../architecture.md) §8 | Narrative Spec, UI-Mapping, Sicherheit |
| [backend.md](../backend.md) | Backend-Implementierung |

## Quick Start

```bash
# Frontend Types
npx openapi-typescript api/openapi.yaml -o frontend/lib/api/schema.d.ts

# Backend (oapi-codegen) — siehe backend.md §11
make -C backend openapi

# Lint
npx @redocly/cli lint api/openapi.yaml
```

Live: `GET /api/v1/openapi.json` (embedded im Backend-Binary).

## Design-Prinzipien

1. **Ressourcen:** `CatalogApp` (Store) vs. `Stack` (installiert).
2. **Domains:** `url = https://{subdomain}.{main_domain}`; Subdomain-Regex serverseitig.
3. **Async:** Deploy und schwere Aktionen → `Job` + `202 Accepted`.
4. **PATCH + redeploy:** `redeploy: true` → `202 Job` (nicht synchron `200`).
5. **Metriken:** `cpu_percent` 0–100 (Dashboard-Ringe), optional `cpu_cores`.
6. **Fehler:** RFC 7807; Validierung → `422` + `errors[]`.
7. **Realtime:** SSE `/events`; WebSocket nur Terminal.
8. **Secrets:** `.env` maskiert; PATCH mit `***` = unverändert.

## Öffentliche Endpunkte (ohne Auth)

`GET /health`, `GET /openapi.json`, `GET /auth/status`, `POST /auth/setup`, `POST /auth/login`, `GET /catalog/*`
