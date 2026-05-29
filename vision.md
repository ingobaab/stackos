# Projektbeschreibung — Neuimplementierung einer modernen Docker-App-Management-Plattform

> **Doc-Index:** [README.md](./README.md) · **Technischer MVP-Vertrag:** [architecture.md](./architecture.md) · **Frontend:** [frontend.md](./frontend.md) · **Backend:** [backend.md](./backend.md)

# Vision

Das Projekt ist eine moderne, minimalistische und visuell hochwertige Weboberfläche zur Verwaltung containerisierter Anwendungen auf Basis von Docker Compose — betrieben auf einem **VPS im Web**.

Die Benutzeroberfläche soll sich nicht wie ein klassisches Adminpanel anfühlen, sondern wie ein moderner App Store bzw. ein Betriebssystem-Launcher:

* Apple-artige UX
* minimalistisch
* weich
* visuell ruhig
* touchfreundlich
* responsive
* app-zentriert statt container-zentriert

## Zielgruppe

Langfristig: Selfhosting-Enthusiasten, Entwickler, kleine Teams, Homelab- und VPS-Betreiber.

**MVP (erste Version):** Single-VPS mit öffentlichen Domains via Traefik und Let's Encrypt. Homelab- und Multi-Node-Szenarien folgen später.

## Nutzererlebnis

Im **Happy Path** arbeitet der Nutzer nicht mit Docker:

* Apps erscheinen als Kacheln
* Installationen erfolgen per Klick
* Einstellungen werden über Formulare geändert (aus Katalog-`env_schema`)
* Runtime-Status wird live angezeigt

**Power User (MVP, optional):** Custom Install mit YAML und Bearbeiten von Compose unter `/store/custom` bzw. Stack-Detail — bewusst nicht auf der Startseite.

Docker Compose bleibt intern die technische Source of Truth.

---

# Architektur-Grundsatz

## Docker Compose bleibt Source of Truth

Das System erzeugt keine proprietären App-Definitionen.

Jede App basiert auf:

* `docker-compose.yml`
* optionaler `.env`
* vom Backend injizierten Traefik-Labels
* `metadata.json` pro Stack

Die Compose-Datei bleibt exportierbar, editierbar, portabel und mit normalen Docker-Tools kompatibel. Das System abstrahiert Compose nur für die UI.

---

# Domains & Traefik

Bei der **Erst-Installation** wird eine **Hauptdomain** (`MAIN_DOMAIN`) gesetzt, z. B. `example.com`.

Voraussetzung: Wildcard-DNS `*.example.com` → VPS (A/AAAA-Record).

Jede App erhält eine **Subdomain** unter dieser Hauptdomain:

| Katalog-Vorgabe | Ergebnis |
|-----------------|----------|
| `default_subdomain: photos` | `https://photos.example.com` |
| Nutzer wählt `immich` | `https://immich.example.com` |

Traefik-Label (vom Backend generiert):

```yaml
traefik.http.routers.immich.rule: "Host(`photos.example.com`)"
```

Das Panel selbst läuft z. B. unter `panel.example.com` (ebenfalls unter `MAIN_DOMAIN` konfigurierbar).

Details: [architecture.md](./architecture.md) (Abschnitte 6–7).

---

# Verwendung von Docker Labels

**MVP:** Labels werden primär vom **Backend beim Deploy** gesetzt (Traefik, Stack-Zuordnung).

| Label | Zweck |
|-------|--------|
| `traefik.*` | Routing, TLS, Let's Encrypt |
| `com.stackos.stack-id` | Managed vs. External Apps |

Katalog-Metadaten (Icon, Kategorie, `env_schema`) liegen in **statischen Katalog-Dateien** im Backend-Repo — nicht in Container-Labels.

Optionale `app.*`-Labels für External-App-Erkennung: Phase 2.

---

# Zielarchitektur

> Deploy-Modell, Module, API: [architecture.md](./architecture.md) · UI-Details: [frontend.md](./frontend.md)

## Frontend

* Nuxt 4 (Vue 3), **SPA-only im MVP**
* TypeScript, Tailwind CSS, shadcn-vue, Pinia
* Embla Carousel, Lucide Icons
* Rein API-driven, vom Backend entkoppelt

## Backend

* **Go + Fiber**
* Docker SDK, `docker compose` CLI
* **SQLite** (MVP); PostgreSQL optional später
* Modularer Monolith, API-first
* **SSE** für Live-Updates; **WebSocket** für Terminal

---

# Kernmodule (Backend)

| Modul | Verantwortung |
|-------|---------------|
| **catalog** | Installierbare Apps, Kategorien, Icons, `env_schema` |
| **stacks** | Compose-Projekte, Lifecycle, Metadaten |
| **traefik** | Label-Generierung, Domain-Validierung |
| **docker** | Container, Logs, Inspect |
| **jobs** | Async Deploy mit Fortschritt |
| **auth** | Login, Erst-Setup (Admin + `MAIN_DOMAIN`) |
| **metrics** | Host CPU/RAM/Disk |
| **terminal** | WebShell via WebSocket |

---

# Settings & Formulare

Dynamische Install-/Settings-Formulare kommen aus dem **Katalog-`env_schema`**, nicht aus Docker Labels.

Beispiel Katalog-Eintrag:

```yaml
default_subdomain: photos
env_schema:
  - key: TZ
    default: Europe/Berlin
  - key: SMTP_HOST
    label: SMTP Host
```

Beim Install merged das Backend: Template + Nutzer-Env + Traefik-Labels + `.env`.

API: `GET /catalog/apps/{id}` (Schema), `PATCH /stacks/{id}` (Werte ändern).

---

# Authentifizierung

VPS im Web → Auth ist MVP-Pflicht.

* Erst-Setup: Admin anlegen + `MAIN_DOMAIN` + Panel-Subdomain
* Login: E-Mail/Passwort, JWT in HttpOnly Cookie
* **MVP: nur Rolle `admin`** (Operator-Rollen: Phase 2)

Details: [architecture.md](./architecture.md) §7.

---

# API

**Kanonischer Vertrag:** [architecture.md](./architecture.md) §8 → künftig `api/openapi.yaml`.

## Prinzipien

* REST, JSON, Basis `/api/v1`
* Fehler: RFC 7807
* **SSE** (`/events`, `/metrics/host/stream`, Job-Events) für Metriken, Jobs, Status
* **WebSocket** nur für Terminal (`/ws/terminal`)

## Begriffsmapping (UI ↔ API)

| UI-Begriff | API-Ressource |
|------------|---------------|
| App im Store | `CatalogApp` — `GET /catalog/apps` |
| Installierte App | `Stack` — `GET /stacks` |
| Installieren | `POST /stacks` mit `catalog_id` + `subdomain` |
| App-Einstellungen | `env` in `GET/PATCH /stacks/{id}` |
| Logs | `GET /containers/{id}/logs` (pro Service-Container) |
| Host-Metriken | `GET /metrics/host` |

Keine parallele `/api/apps`-Spec in diesem Dokument.

---

# Frontend Lastenheft

> UI-Patterns, Stack, Komponenten: [frontend.md](./frontend.md)

## Ziel

App-zentriert, schön, touchfähig. Docker-Terminologie ist in der UI unsichtbar.

Der Nutzer verwaltet **Apps, Domains, Einstellungen, Status**.

Container und YAML sind **nicht** Teil des Happy Path — External Apps auf dem Dashboard sind optional sichtbare Fremd-Container; Container-Liste ist P1/P2.

## Hauptbereiche (MVP)

| Bereich | Inhalt |
|---------|--------|
| Dashboard | Uhr, CPU/RAM, Storage, Job-Karussell, App-Kacheln, External Apps |
| App Store | Featured-Karussell, Grid, Install-Dialog |
| Stack-Detail | Status, URL, Logs, Terminal |
| Custom Install | YAML + Subdomain (Power User) |
| Login / Setup | Auth + Hauptdomain |

**Nicht im MVP-Dashboard:** Netzwerk-Widget (Phase 2).

## Featured-Karussell

Embla Carousel: snap scrolling, touch, keyboard — **kein Autoplay** im MVP.

## Live-Updates

SSE für Installationsfortschritt, Metriken, Status. WebSocket nur für Terminal.

## Animationen

CSS transitions im MVP; optionale Motion-Library später.

## Architektur-Regeln

* Frontend kennt kein Docker — nur Stacks, Katalog, Container-IDs als technische Referenz für Logs/Terminal
* Backend übersetzt Compose, Labels, Runtime in API-State

---

# Deployment

* Panel, Traefik und App-Stacks via Docker Compose auf dem VPS
* Traefik: einziger öffentlicher Einstieg (80/443), Let's Encrypt

---

# Nicht-Ziele des MVP

* Kubernetes, Multi-Node, Microservices
* RBAC / Operator-Rollen / Teams
* Marketplace-Accounts, Billing, Plugin-System
* Visueller Compose-Editor (Dockhand-Style)
* Label-getriebene Settings-Engine
* OIDC/SSO, Benachrichtigungen
* Autoplay im Karussell, Netzwerk-Widget

**Im MVP enthalten (Power User):** Custom Install mit YAML; `GET/PUT /stacks/{id}/compose` für Admin.

---

# Ziel des MVP

**Erlebnis:** moderner App Store auf einem VPS — CasaOS-inspirierte Optik, Dockhand/Arcane-Kernfunktionen.

**Technisch:** einfach, wartbar, Compose-kompatibel, modular, sauber abstrahiert.
