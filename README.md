# StackOS

Neuimplementierung einer modernen Docker-App-Management-Plattform: **App-Store-Oberfläche** (CasaOS-inspiriert) mit **Compose-, Traefik- und Container-Funktionen** (Dockhand/Arcane-Niveau) — für den Betrieb auf einem **VPS im Web**.

Docker Compose bleibt intern die Source of Truth; das Panel abstrahiert Deploy, Domains und Status für die UI.

Apps sind unter **`https://{subdomain}.{main_domain}`** erreichbar (Wildcard-DNS `*.{main_domain}` → VPS). Die Hauptdomain wird bei der Erst-Installation gesetzt.

---

## Dokumentation

| Dokument | Inhalt | Kanonisch für |
|----------|--------|---------------|
| [vision.md](./vision.md) | Vision, UX-Ziele, Domänenmodell, Begriffsmapping | **Produkt & UX** (Was / Warum) |
| [architecture.md](./architecture.md) | Systemkontext, MVP-Scope, API-Vertrag, Traefik, Auth, Phasen | **Technische Umsetzung** (Wie) |
| [frontend.md](./frontend.md) | UI-Patterns, Frontend-Stack, Routing, Komponenten | **Frontend** (Look & Build) |
| [backend.md](./backend.md) | Go/Fiber-Stack, Schichten, Module, Flows | **Backend** (Build & Runtime) |

Geplant:

| Pfad | Inhalt |
|------|--------|
| [api/openapi.yaml](./api/openapi.yaml) | Maschinenlesbare API-Spec (**kanonisch** für Implementierung) |
| `docs/adr/` | Architecture Decision Records |
| `docs/design/` | UI-Mockups (Komponenten-Inventar: [frontend.md](./frontend.md) §6) |

---

## Lesereihenfolge

1. **[vision.md](./vision.md)** — Zielbild, Nutzererlebnis, Domains  
2. **[architecture.md](./architecture.md)** — MVP, API, Deploy, Auth  
3. **[frontend.md](./frontend.md)** — UI-Stack und Patterns  
4. **[backend.md](./backend.md)** — Backend-Architektur und Module  
5. **[api/openapi.yaml](./api/openapi.yaml)** — API-Vertrag (Types, Mock, Contract-Tests)

---

## Kanonizität

| Thema | Maßgeblich |
|-------|------------|
| Produktvision, UX, App-Store-Metapher | [vision.md](./vision.md) |
| MVP-Scope, API, Traefik, Auth, `MAIN_DOMAIN` | [architecture.md](./architecture.md) |
| Frontend-Stack, UI-Komponenten, Routing | [frontend.md](./frontend.md) |
| Backend-Stack, Module, Job-Worker | [backend.md](./backend.md) |
| API-Schemas | [api/openapi.yaml](./api/openapi.yaml) |

Entscheidungen (Stand konsolidiert): VPS-MVP, Go + Fiber, SQLite, Nuxt SPA, SSE + Terminal-WS, nur Admin-Rolle, Subdomains unter einer konfigurierbaren Hauptdomain.

---

## Projektstatus

**Phase 0 Foundation:** Backend-Skeleton unter `backend/` — baut, migriert SQLite, liefert `GET /api/v1/health` und `GET /api/v1/openapi.json`. Frontend und Auth folgen.

```bash
cd backend && make build && STACKOS_DATA_DIR=./.data make run
```
