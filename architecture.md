# Architektur — MVP

> **Arbeitstitel:** StackOS (Name offen)  
> **Ziel:** Neues, schlankes Control-Panel für einen **VPS im Web** — schöne CasaOS-inspirierte Oberfläche, solide Dockhand/Arcane-Funktionalität darunter.  
> **Stand:** Initialer MVP-Entwurf zur gemeinsamen Frontend-/Backend-Entwicklung.  
> **Überblick:** [README.md](./README.md) · **Produkt & UX:** [vision.md](./vision.md) · **Frontend:** [frontend.md](./frontend.md)

Dieses Dokument ist der **technische MVP-Vertrag** (API, Deploy, Auth). Bei Widersprüchen zu [vision.md](./vision.md) gilt hier definiertes MVP-Scope.

---

## 1. Ausgangslage

### 1.1 Was wir von CasaOS übernehmen (nur UX, nicht Architektur)

Die Screenshots zeigen eine **Dashboard- und App-Store-Oberfläche** mit:

| Bereich | UI-Element | Zweck |
|--------|------------|--------|
| **Dashboard** | Uhr/Datum-Widget | Orientierung, „Home“-Gefühl |
| | CPU-/RAM-Ringe | Host-Ressourcen auf einen Blick |
| | Storage-Widget | Belegter Speicher, Gesundheitsstatus |
| | Suchleiste | Apps/Services finden |
| | Installations-Karussell | Laufende Deployments mit Fortschritt/Fehler |
| | **App**-Sektion | Vom Store installierte, kuratierte Stacks |
| | **External Apps** | Weitere laufende Container mit Web-UI |
| | Footer | Branding, Community-Links, Terminal-Zugang |
| **App Store** | Featured-Karussell (horizontal) | Empfohlene Apps |
| | Kategorie-Filter + Suche | Katalog navigieren |
| | App-Karten | Icon, Name, Kurzbeschreibung, Kategorie, „Install“ |
| | **Custom Install** | Manuelles Compose-Deployment |

**Design-Leitlinie:** Apple-artig — viel Weißraum, abgerundete Karten, dezente Schatten, klare Typografie, sanfte Animationen beim Karussell. Keine technischen YAML-Formulare auf der Startseite.

### 1.2 Was wir von Dockhand / Arcane übernehmen (Funktion)

| Funktion | MVP | Später |
|----------|-----|--------|
| Compose-Stacks deployen | ✅ | |
| Compose bearbeiten (YAML + `.env`) | ✅ | |
| Stack up / down / restart / redeploy | ✅ | |
| Container start/stop/restart/logs | ✅ | |
| Live-Metriken (CPU, RAM, Disk) | ✅ | |
| Web-Terminal (WebSocket) | ✅ | |
| Traefik + Let's Encrypt | ✅ | |
| App-Katalog / Templates | ✅ (statisch) | Git-Sync |
| Bilder pull/prune | ⚠️ minimal | Vollständig |
| Netzwerke/Volumes verwalten | ⚠️ read-only | CRUD |
| Multi-Host / Agent | ❌ | Optional |
| Vulnerability-Scan | ❌ | Optional |
| OIDC/SSO | ❌ | Phase 2 |
| Datei-Browser im Container | ❌ | Optional |
| Benachrichtigungen | ❌ | Phase 2 |

### 1.3 Bewusste Nicht-Ziele (MVP)

- Kein Gateway mit dynamischer Routen-Registrierung (CasaOS-Muster)
- Kein Heimnetz-/Samba-/Cloud-Drive-Management
- Kein Message-Bus-Ökosystem
- Kein Multi-Tenant auf einem VPS (ein Betreiber, ggf. mehrere Benutzer)
- Keine Abhängigkeit von installierten „System-Apps“ (Nextcloud, …) — nur Docker

---

## 2. Produktvision (MVP in einem Satz)

**Ein schönes Web-Dashboard, mit dem ein Admin auf einem VPS per Klick oder YAML Docker-Compose-Stacks deployt; Traefik terminiert HTTPS automatisch via Let's Encrypt; Container lassen sich überwachen, loggen und per Browser-Terminal bedienen.**

---

## 3. Systemkontext

```mermaid
flowchart TB
    subgraph internet [Internet]
        User[Browser]
        LE[Let's Encrypt]
    end

    subgraph vps [VPS]
        subgraph edge [Edge]
            Traefik[Traefik v3]
        end

        subgraph panel [Control Panel]
            FE[Frontend SPA]
            API[Backend API]
            WS[WebSocket Hub]
        end

        subgraph runtime [Docker Engine]
            Stacks[Compose Stacks]
            Ext[Externe Container]
        end

        DS[(SQLite)]
        FS[/data/stacks/]
        SOCK[/var/run/docker.sock/]
    end

    User -->|HTTPS| Traefik
    Traefik -->|panel.example.com| FE
    Traefik -->|api.example.com| API
    Traefik -->|*.example.com| Stacks
    LE <-->|ACME HTTP-01/DNS-01| Traefik

    FE -->|REST + WS| API
    API --> DS
    API --> FS
    API -->|Docker API| SOCK
    WS -->|attach/exec| SOCK
    API -->|compose up/down| FS
```

### 3.1 Laufzeit auf dem VPS (Referenz-Compose, nicht MVP-Code)

Das Panel selbst läuft als Stack neben Traefik:

- **Traefik:** Einziger öffentlicher Einstieg (80/443), `certificatesResolvers.letsencrypt`
- **Panel-Backend:** Go **Fiber**, Docker-Socket (read-only oder über Socket-Proxy), persistentes `/data`, **SQLite**
- **Panel-Frontend:** Statische Assets, vom Backend oder Traefik ausgeliefert
- **Netzwerk `proxy`:** Alle öffentlich erreichbaren App-Services hängen hier

Vom Backend verwaltete Stacks erhalten **generierte Traefik-Labels** beim Deploy — keine manuelle Router-Registrierung.

---

## 4. Architekturprinzipien

1. **API-first:** OpenAPI 3.1 ist der Vertrag zwischen Frontend und Backend; keine undokumentierten Endpunkte.
2. **Single source of truth:** Jeder verwaltete Stack = Ordner unter `/data/stacks/{slug}/` mit `compose.yml` + `.env` + `metadata.json`.
3. **Imperativ + deklarativ:** UI-Aktionen (Install, Restart) → Backend schreibt Dateien → `docker compose` ausführen.
4. **Events statt Polling:** Installationsfortschritt, Metriken und Logs über SSE/WebSocket streamen.
5. **Secure by default:** Kein anonymer Zugriff; WebSocket-Tokens kurzlebig; Docker-Socket nicht direkt ans Frontend.
6. **Schöne Fassade, dünne Domain:** Kein „God-Service“ — getrennte Module im Backend (Auth, Catalog, Stacks, Docker, Metrics, Terminal).
7. **Hauptdomain zentral:** `MAIN_DOMAIN` beim Setup; App-URLs = `{subdomain}.{MAIN_DOMAIN}`; Wildcard-DNS auf VPS.

---

## 5. MVP Feature-Set

### 5.1 Frontend (Seiten & Komponenten)

| Route | Inhalt | MVP-Priorität |
|-------|--------|---------------|
| `/login` | E-Mail/Passwort, Fehlerfeedback, „Erst-Setup“ wenn kein Admin existiert | P0 |
| `/` | **Dashboard** — Widgets, Karussell, App-Raster | P0 |
| `/store` | **App Store** — Featured, Filter, Suche, Install-Dialog | P0 |
| `/store/custom` | **Custom Install** — Name, Domain, YAML, Env-Vars, Vorschau Labels | P0 |
| `/stacks` | Liste aller Stacks mit Status-Badge | P0 |
| `/stacks/:id` | Detail — Services, Aktionen, Logs, Env, Domain-Links | P0 |
| `/stacks/:id/terminal` | WebShell (xterm.js) — Service/Container wählen | P0 |
| `/containers` | Alle Container (managed + external), Filter, Quick-Actions | P2 |
| `/settings` | Profil, Passwort, `MAIN_DOMAIN`, Panel-Subdomain | P1 |

#### Dashboard — MVP-Widgets

| Widget | Datenquelle | Verhalten |
|--------|-------------|-----------|
| Uhr/Datum | Client | Lokal |
| CPU | `GET /metrics/host` | Ring + %; SSE-Update alle 5s |
| RAM | `GET /metrics/host` | Ring + GB |
| Storage | `GET /metrics/host` | Used/Total, Status „healthy/warn“ |
| Installations-Karussell | `GET /jobs?status=running,failed` | Wie Screenshot: Fortschritt, Fehlertext, Link „Details“ |
| App-Sektion | `GET /stacks?source=catalog` | Icons der Store-Installationen |
| External Apps | `GET /containers?exposed=true&managed=false` | Auto-Icon + Name; Klick → externe URL |

#### App Store — MVP-Verhalten

- **Featured:** horizontal scrollend, Endlos-Loop optional in Phase 2
- **Karte:** Icon, Name, Tagline, Kategorie-Chip, „Install“
- **Install-Dialog:** Subdomain (`photos` → `https://photos.example.com` bei `MAIN_DOMAIN=example.com`), optionale Env-Overrides
- **Custom Install:** freies YAML + Domain + Projektname

### 5.2 Backend (Module)

| Modul | Verantwortung |
|-------|---------------|
| **auth** | Login, JWT/Session, Passwort-Hash (argon2id), Rolle `admin` (MVP) |
| **bootstrap** | Erst-Admin, `MAIN_DOMAIN`, Panel-Subdomain, Traefik-Resolver |
| **catalog** | Statischer App-Katalog (JSON/YAML im Repo), Featured-Liste, Kategorien |
| **stacks** | CRUD für Stack-Metadaten + Compose-Dateien, Lifecycle (up/down/restart/redeploy) |
| **traefik** | Label-Generator, Domain-Validierung, Konfliktprüfung |
| **docker** | Container-Liste, Inspect, Logs (follow), Events |
| **jobs** | Async Deploy/Install mit Fortschritt und Fehlerprotokoll |
| **metrics** | Host CPU/RAM/Disk via gopsutil o.ä. |
| **terminal** | WebSocket-Proxy zu Docker attach/exec |
| **realtime** | SSE/WebSocket-Broadcast (jobs, metrics) |

---

## 6. Deploy- & Traefik-Modell

### 6.1 Stack-Lebenszyklus

```mermaid
sequenceDiagram
    participant UI as Frontend
    participant API as Backend
    participant FS as /data/stacks
    participant DC as docker compose
    participant TR as Traefik

    UI->>API: POST /stacks (catalog or custom)
    API->>API: Validate YAML, domain, slug
    API->>FS: Write compose.yml, .env, metadata.json
    API->>API: Inject Traefik labels + network
    API->>DC: compose up -d
    DC-->>TR: Container labels registered
    TR-->>TR: Request LE certificate
    API-->>UI: Job events (pulling, starting, healthy, error)
```

### 6.2 Label-Konvention (Backend generiert)

Für jeden öffentlichen Service im Stack:

```yaml
labels:
  - com.stackos.stack-id={stack_uuid}
  - traefik.enable=true
  - traefik.docker.network=proxy
  - traefik.http.routers.{stack}-{service}.rule=Host(`{subdomain}.{main_domain}`)
  - traefik.http.routers.{stack}-{service}.entrypoints=websecure
  - traefik.http.routers.{stack}-{service}.tls.certresolver=letsencrypt
  - traefik.http.services.{stack}-{service}.loadbalancer.server.port={port}
```

`{subdomain}` + `{main_domain}` ergeben die öffentliche URL, z. B. `photos` + `example.com` → `https://photos.example.com`.

Backend-Konfiguration (global, gesetzt beim Erst-Setup, persistiert in DB):

| Variable | Beispiel | Beschreibung |
|----------|----------|--------------|
| `MAIN_DOMAIN` | `example.com` | Hauptdomain; Wildcard `*.example.com` → VPS |
| `PANEL_SUBDOMAIN` | `panel` | Panel unter `panel.example.com` |
| `TRAEFIK_NETWORK` | `proxy` | Docker-Netzwerk für öffentliche Services |
| `CERT_RESOLVER` | `letsencrypt` | Traefik ACME-Resolver |

DNS: Ein A/AAAA-Record für `*.example.com` (Wildcard) auf die VPS-IP. Alternativ einzelne A-Records pro Subdomain — Wildcard ist für MVP empfohlen.

### 6.3 Katalog-Template-Format

```yaml
# catalog/immich.yaml
id: immich
name: Immich
tagline: Self-hosted photo and video backup
category: Media
icon: /catalog/icons/immich.svg
featured: true
featured_order: 1
compose: |
  services:
    immich:
      image: ghcr.io/immich-app/immich-server:latest
      ...
default_subdomain: photos
exposed_port: 2283
env_schema:
  - key: TZ
    default: Europe/Berlin
    required: false
```

Beim Install: Backend setzt Traefik-Label `Host(`photos.example.com`)` (wenn `MAIN_DOMAIN=example.com` und Vorgabe-Subdomain `photos`). Nutzer kann Subdomain im Dialog überschreiben.

---

## 7. Authentifizierung & Autorisierung

### 7.1 MVP-Modell

| Aspekt | Entscheidung |
|--------|--------------|
| Mechanismus | **JWT in HttpOnly Cookie** (oder Bearer für API-Tools) |
| Erst-Setup | `GET /auth/status` → `{ "initialized": false }` → Setup: Admin + **`MAIN_DOMAIN`** + Panel-Subdomain |
| Passwort | Min. 12 Zeichen, argon2id |
| Session | Access Token 15 min, Refresh Token 7 Tage (Rotation) |
| Rollen | **MVP: nur `admin`** — Operator/User-Rollen in Phase 2 |
| WebSocket | Kurzlebiges Token via `POST /terminal/sessions` (30s Gültigkeit) |

### 7.2 Geschützte Ressourcen

- Alle `/api/v1/*` außer `/auth/login`, `/auth/status`, `/health`
- WebSocket `/ws/terminal` — Token-Pflicht
- SSE `/events` — Cookie/Token

### 7.3 Frontend-Verhalten

- Route-Guards: unauthenticated → `/login`
- 401 → Refresh versuchen → sonst Logout
- Kein JWT in `localStorage` (XSS-Risiko)

---

## 8. API-Vertrag (Frontend ↔ Backend)

**Basis-URL:** `https://api.example.com/api/v1` (oder Panel-Host mit `/api/v1`-Prefix)  
**Format:** JSON, UTF-8, ISO-8601 Timestamps  
**Fehler:** RFC 7807 `application/problem+json`

> **Hinweis:** Detail-Spec und Schemas: [api/openapi.yaml](./api/openapi.yaml). Live-Spec: `GET /api/v1/openapi.json`.

```json
{
  "type": "https://stackos/errors/domain-conflict",
  "title": "Domain already in use",
  "status": 409,
  "detail": "Subdomain 'photos' is already assigned to stack 'immich'.",
  "instance": "/api/v1/stacks"
}
```

**Backend-Implementierung:** [backend.md](./backend.md)

---

### 8.1 Auth

| Method | Path | Beschreibung |
|--------|------|--------------|
| GET | `/auth/status` | `{ initialized, version }` |
| POST | `/auth/setup` | Erst-Admin + **`main_domain`** + `panel_subdomain` (nur wenn `!initialized`) |

**POST `/auth/setup` Body:**

```json
{
  "email": "admin@example.com",
  "password": "…",
  "name": "Admin",
  "main_domain": "example.com",
  "panel_subdomain": "panel"
}
```

Ergebnis: Panel unter `https://panel.example.com`, App-URLs unter `https://{subdomain}.example.com`.
| POST | `/auth/login` | `{ email, password }` → Set-Cookie |
| POST | `/auth/logout` | Session invalidieren |
| POST | `/auth/refresh` | Access Token erneuern |
| GET | `/auth/me` | `{ id, email, role, name }` |
| PATCH | `/auth/me` | Profil/Passwort ändern |

---

### 8.2 Katalog (App Store)

| Method | Path | Beschreibung |
|--------|------|--------------|
| GET | `/catalog/apps` | Query: `?category=&q=&featured=` → Liste |
| GET | `/catalog/apps/{id}` | Detail inkl. `env_schema`, `compose` (admin only oder redacted) |
| GET | `/catalog/categories` | `[{ id, name, count }]` |
| GET | `/catalog/featured` | Sortierte Featured-Liste für Karussell |

**Response `CatalogApp` (Liste):**

```json
{
  "id": "adguard",
  "name": "AdGuard Home",
  "tagline": "Network-wide ads & trackers blocking DNS server",
  "category": "Network",
  "icon_url": "/api/v1/catalog/assets/icons/immich.svg",
  "featured": true
}
```

---

### 8.3 Stacks (Projekte)

| Method | Path | Beschreibung |
|--------|------|--------------|
| GET | `/stacks` | Alle Stacks; Query: `source=catalog|custom`, `status=` |
| POST | `/stacks` | Neuen Stack anlegen + Deploy starten (async Job) |
| GET | `/stacks/{id}` | Detail: services, domains, status, env (maskiert) |
| PATCH | `/stacks/{id}` | Metadaten / Env / Compose aktualisieren |
| POST | `/stacks/{id}/actions/{action}` | `up`, `down`, `restart`, `redeploy` |
| DELETE | `/stacks/{id}` | Query: `?volumes=keep|delete` |
| GET | `/stacks/{id}/compose` | Raw YAML (Admin) |
| PUT | `/stacks/{id}/compose` | YAML ersetzen + optional redeploy |

**POST `/stacks` — Install aus Store:**

```json
{
  "source": "catalog",
  "catalog_id": "adguard",
  "name": "AdGuard Home",
  "subdomain": "photos",
  "env": { "TZ": "Europe/Berlin" }
}
```

Voraussetzung: `MAIN_DOMAIN=example.com` → öffentliche URL `https://photos.example.com`.

**POST `/stacks` — Custom Install:**

```json
{
  "source": "custom",
  "name": "My App",
  "subdomain": "myapp",
  "compose_yaml": "services:\n  web:\n    image: nginx:alpine\n    ...",
  "env": { "FOO": "bar" },
  "exposed_services": [
    { "service": "web", "port": 80, "public": true }
  ]
}
```

**Response `Stack`:**

```json
{
  "id": "uuid",
  "slug": "immich",
  "name": "Immich",
  "source": "catalog",
  "catalog_id": "immich",
  "status": "running",
  "status_detail": "2/2 services healthy",
  "subdomain": "photos",
  "url": "https://photos.example.com",
  "created_at": "2026-05-29T10:00:00Z",
  "updated_at": "2026-05-29T10:05:00Z",
  "services": [
    {
      "name": "immich",
      "state": "running",
      "image": "ghcr.io/immich-app/immich-server:latest",
      "ports": [],
      "public_url": "https://photos.example.com"
    }
  ]
}
```

**Status-Enum:** `pending` | `deploying` | `running` | `partial` | `stopped` | `error`

---

### 8.4 Container (inkl. External Apps)

| Method | Path | Beschreibung |
|--------|------|--------------|
| GET | `/containers` | Query: `managed=true|false`, `exposed=true` |
| GET | `/containers/{id}` | Inspect (gekürzt) |
| POST | `/containers/{id}/actions/{action}` | `start`, `stop`, `restart`, `remove` |
| GET | `/containers/{id}/logs` | Query: `tail=`, `since=`; `Accept: text/plain` |
| GET | `/containers/{id}/logs/stream` | **SSE** oder WebSocket Log-Stream |

**Response `Container` (Dashboard External Apps):**

```json
{
  "id": "abc123",
  "name": "mailcowdockerized-nginx-mailcow-1",
  "image": "nginx:alpine",
  "state": "running",
  "managed": false,
  "stack_id": null,
  "exposed_url": "https://mail.example.com",
  "icon": "generic"
}
```

`exposed_url` wird aus Traefik-Labels oder veröffentlichten Ports abgeleitet (best effort).

---

### 8.5 Jobs (Installations-Karussell)

| Method | Path | Beschreibung |
|--------|------|--------------|
| GET | `/jobs` | Query: `status=running,failed&limit=10` |
| GET | `/jobs/{id}` | Detail inkl. Log-Zeilen |
| GET | `/jobs/{id}/events` | SSE-Fortschritt |

**Response `Job`:**

```json
{
  "id": "uuid",
  "type": "stack_deploy",
  "stack_id": "uuid",
  "stack_name": "Budibase",
  "status": "running",
  "progress": 65,
  "phase": "pulling_images",
  "message": "Pulling image budibase/budibase:latest",
  "error": null,
  "started_at": "2026-05-29T11:50:00Z"
}
```

**Phasen:** `validating` → `writing_files` → `pulling_images` → `creating` → `waiting_healthy` → `done` | `failed`

---

### 8.6 Metriken (Dashboard-Widgets)

| Method | Path | Beschreibung |
|--------|------|--------------|
| GET | `/metrics/host` | Snapshot |
| GET | `/metrics/host/stream` | SSE alle 5s |

**Response:**

```json
{
  "cpu_percent": 19,
  "cpu_cores": 4,
  "cpu_temp_c": null,
  "memory_used_bytes": 6200000000,
  "memory_total_bytes": 8200000000,
  "disk_used_bytes": 72730000000,
  "disk_total_bytes": 388430000000,
  "disk_status": "healthy",
  "uptime_seconds": 864000
}
```

`cpu_percent` ist **0–100** (normalisiert für Dashboard-Ringe). Details: [api/openapi.yaml](./api/openapi.yaml) `HostMetrics`.

---

### 8.7 Terminal (WebShell)

| Method | Path | Beschreibung |
|--------|------|--------------|
| POST | `/terminal/sessions` | Session anlegen |
| WS | `/ws/terminal?token=...` | Binär/Text PTY-Stream |

**POST Body:**

```json
{
  "target_type": "container",
  "container_id": "abc123",
  "shell": "/bin/sh",
  "cols": 120,
  "rows": 30
}
```

**Response:**

```json
{
  "session_id": "uuid",
  "ws_url": "/ws/terminal?token=eyJ...",
  "expires_at": "2026-05-29T12:01:00Z"
}
```

**WebSocket-Protokoll (JSON control + binary stdout):**

| Client → Server | `{ "type": "resize", "cols": 120, "rows": 40 }` |
| Client → Server | `{ "type": "input", "data": "ls\n" }` (oder raw bytes) |
| Server → Client | binary PTY output |
| Server → Client | `{ "type": "exit", "code": 0 }` |

---

### 8.8 Realtime (global)

| Method | Path | Beschreibung |
|--------|------|--------------|
| GET | `/events` | SSE-Multiplex: `job.*`, `stack.*`, `container.*`, `metrics.host` |

Frontend abonniert einmal auf dem Dashboard; App Store kann bei Bedarf nur REST nutzen.

---

### 8.9 System

| Method | Path | Beschreibung |
|--------|------|--------------|
| GET | `/health` | `{ "status": "ok" }` — unauthenticated |
| GET | `/version` | `{ "version", "commit", "docker" }` |
| GET | `/settings` | Admin: `main_domain`, `panel_subdomain`, Traefik/Resolver |
| PATCH | `/settings` | Admin: `main_domain`, Resolver-Name |

---

## 9. Datenmodell (persistiert)

```mermaid
erDiagram
    User ||--o{ Session : has
    Stack ||--|{ StackService : contains
    Stack ||--o{ Job : triggers
    Stack }o--o| CatalogApp : "installed from"

    User {
        uuid id PK
        string email
        string password_hash
        enum role
        datetime created_at
    }

    Stack {
        uuid id PK
        string slug UK
        string name
        enum source
        string catalog_id
        string subdomain UK
        enum status
        string compose_path
        json metadata
        datetime created_at
    }

    Job {
        uuid id PK
        uuid stack_id FK
        enum type
        enum status
        int progress
        string phase
        text log
        datetime started_at
        datetime finished_at
    }

    Setting {
        string key PK
        json value
    }
```

**Dateisystem (pro Stack):**

```
/data/stacks/{slug}/
  compose.yml      # effektives Compose inkl. Traefik-Labels
  compose.src.yml  # optional: Original ohne Labels (Custom)
  .env             # Secrets — nie ans Frontend unmaskiert
  metadata.json    # id, name, subdomain, catalog_id, ...
```

---

## 10. Frontend ↔ Backend Mapping (Screenshots)

| Screenshot-Element | API-Aufrufe |
|--------------------|-------------|
| CPU/RAM-Ringe | `GET /metrics/host/stream` |
| Storage-Widget | `GET /metrics/host` |
| Installations-Karussell | `GET /jobs?status=running,failed` + SSE |
| App-Kacheln (Budibase, …) | `GET /stacks?source=catalog&status=running` |
| External Apps | `GET /containers?managed=false&exposed=true` |
| App Store Featured | `GET /catalog/featured` |
| App Store Grid | `GET /catalog/apps?category=&q=` |
| Install-Button | `POST /stacks` → Redirect zu `/stacks/{id}` oder Job-Karussell |
| Custom Install | `POST /stacks` mit `source: custom` |
| Terminal (Footer) | `/stacks` oder Quick-Link → `/stacks/{id}/terminal` |
| Suche (Dashboard) | Client-seitig über Stacks + Catalog + Container |

---

## 11. Sicherheit (MVP-Minimum)

| Risiko | Maßnahme |
|--------|----------|
| Docker-Socket | Socket-Proxy (TeachBeacon/docker-socket-proxy) mit minimalen Rechten |
| Compose injection | YAML parse + Schema-Validierung; keine `privileged: true` im Catalog ohne Admin-Flag |
| SSRF via Traefik | Subdomain-Whitelist `[a-z0-9-]`, Länge ≤ 63, reservierte Namen blockieren |
| Terminal | Nur authentifiziert; Rate-Limit; Audit-Log (`user`, `container`, `timestamp`) |
| Secrets | `.env` nie im Klartext an non-admin; Logs maskieren `PASSWORD`, `SECRET`, `TOKEN` |
| CSRF | SameSite Cookies + CSRF-Token bei state-changing Requests |
| HTTPS | Traefik erzwingt TLS; Panel setzt `Strict-Transport-Security` |

---

## 12. MVP-Phasen

### Phase 0 — Fundament (Woche 1–2)

- [ ] OpenAPI-Spec + Mock-Server
- [ ] Auth (Setup inkl. `MAIN_DOMAIN`, Login, JWT)
- [ ] Docker-Anbindung (Liste Container, Stack up/down)
- [ ] Ein manueller Custom-Stack mit Traefik-Labels
- [ ] WebShell WebSocket (Terminal P0)

### Phase 1 — Store & Dashboard (Woche 3–4)

- [ ] Statischer Katalog (5–10 Apps)
- [ ] Install-Flow + Jobs + SSE
- [ ] Dashboard-Widgets + Karussell
- [ ] Stack-Detail + Logs

### Phase 2 — Polish (Woche 5–6)

- [ ] External Apps auf Dashboard
- [ ] Settings (Profil, `MAIN_DOMAIN` ändern)
- [ ] Container-Liste (`/containers`, P2)
- [ ] UI-Feinschliff (Karussell, Dark Mode optional)

### Phase 3 — Härtung

- [ ] Tests (API Contract, Deploy-Integration)
- [ ] Backup/Restore `/data`
- [ ] Operator-Rolle, Multi-User, Audit-Log
- [ ] PostgreSQL-Option, Custom Domains pro Stack (FQDN außerhalb `*.MAIN_DOMAIN`)

---

## 13. Qualitätskriterien für den API-Vertrag

1. **Vollständig typisiert** — jedes Frontend-Model hat ein Backend-Schema.
2. **Breaking Changes** — nur über `/api/v2`; Deprecation-Header.
3. **Idempotenz** — `POST /stacks` mit `Idempotency-Key` Header (optional Phase 2).
4. **Paginierung** — `?cursor=&limit=` für `/containers`, `/jobs`.
5. **Konsistente Enums** — Statuswerte dokumentiert in OpenAPI `enum`.
6. **Streaming dokumentiert** — SSE Event-Typen und WebSocket-Frames in Spec-Anhang.

---

## 14. Entscheidungen (MVP)

| # | Thema | Entscheidung |
|---|-------|--------------|
| 1 | DNS | Wildcard `*.{MAIN_DOMAIN}` → VPS (z. B. `*.example.com`) |
| 2 | URL-Schema | `{subdomain}.{MAIN_DOMAIN}` — z. B. `photos.example.com` |
| 3 | Erst-Setup | Admin + `MAIN_DOMAIN` + Panel-Subdomain |
| 4 | ACME | HTTP-01 wenn Port 80 offen; sonst DNS-01 |
| 5 | Datenbank | SQLite (Single-VPS-MVP) |
| 6 | Managed vs external | External = ohne `com.stackos.stack-id` Label |
| 7 | Health nach Deploy | Warten auf `running` + optional HTTP GET `/` |
| 8 | Compose | Compose Spec v2 (`docker compose`) |
| 9 | Backend | Go + Fiber, modularer Monolith |
| 10 | Auth MVP | Nur Rolle `admin` |
| 11 | Realtime | SSE für Jobs/Metriken; WebSocket nur Terminal |
| 12 | Frontend | Nuxt 4 SPA, Tailwind, shadcn-vue |

---

## 15. Zusammenfassung

Das MVP kombiniert **CasaOS-Optik** mit **Dockhand/Arcane-Kern** auf einem **VPS mit Traefik/Let's Encrypt**. Apps sind unter `{subdomain}.{MAIN_DOMAIN}` erreichbar (Wildcard-DNS). Backend: **Go + Fiber**, DB: **SQLite**. API-Vertrag: Abschnitt 8 → `api/openapi.yaml`.

**Nächster Schritt:** Backend-Scaffold gemäß [backend.md](./backend.md) Phase 0.
