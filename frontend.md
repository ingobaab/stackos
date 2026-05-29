# Frontend — UX-Analyse & Tech-Empfehlung

> **Doc-Index:** [README.md](./README.md) · **Produktvision:** [vision.md](./vision.md) · **API & Deploy:** [architecture.md](./architecture.md)

Dieses Dokument ist **kanonisch für Frontend-Stack, UI-Patterns und Komponenten**. API-Endpunkte: [architecture.md](./architecture.md) §8.

---

## 1. Design-Ziel

Die Oberfläche soll sich **nicht wie ein klassisches Admin-Panel** anfühlen, sondern wie ein **App Store / OS-Launcher**:

| Eigenschaft | Bedeutung |
|-------------|-----------|
| Ruhig | Wenig visuelles Rauschen, klare Hierarchie |
| Weich | Abgerundete Formen, sanfte Übergänge |
| Glassmorphism | Halbtransparente Panels, `backdrop-blur`, dezente Ränder |
| App-zentriert | Kacheln, Namen, Status — nicht Container-IDs und YAML |
| Touch-tauglich | Große Hit-Areas, horizontal scrollbare Bereiche |

Referenz-Stil: iPadOS / tvOS / Launchpad — **nicht** Enterprise-Dashboard (Vuetify, Element Plus).

**Happy Path:** Apps, Domains, Einstellungen, Status — ohne YAML.  
**Power User:** Custom Install + Compose-Editor unter `/store/custom` und Stack-Detail.

---

## 2. UI-Patterns (aus CasaOS-Referenz)

### 2.1 Dashboard

**Linke Spalte — Widgets**

| Widget | Inhalt | Hinweis |
|--------|--------|---------|
| Uhr | Zeit, Datum | Clientseitig |
| System | CPU-, RAM-Ringe | SSE ([architecture.md](./architecture.md) §8.6) |
| Storage | Belegt/Gesamt, Status | Gleiche Quelle |
| Widget-Settings | Anpassung | Phase 2 |

**Nicht im MVP:** Netzwerk-Widget.

**Hauptbereich:** Suchleiste, Job-Karussell, App-Kacheln (Stacks), External Apps (optional), Footer mit Terminal-Link.

### 2.2 App Store

Featured-Karussell (Embla, **ohne Autoplay** im MVP), Kategorie-Filter, Suche, App-Grid, Install-Dialog.

**Install-Dialog:** Subdomain (Vorgabe aus Katalog, z. B. `photos` → Vorschau `https://photos.example.com`), Env-Felder aus `env_schema`.

### 2.3 Weitere Views (MVP)

Login/Setup (Admin + **`main_domain`**), Stack-Detail, Terminal (xterm + WS), Custom Install (YAML).

---

## 3. Visuelles System (Kurz)

`rounded-xl`/`2xl`, Glass-Cards, eine Sans-Serif, neutral + ein Akzent, Lucide + Katalog-Icons.  
Dark Mode: CSS-Variablen vorbereiten; vollständig Phase 2.  
Animationen: **CSS transitions** im MVP (kein Autoplay, kein Dauer-Motion).

---

## 4. Frontend-Stack (kanonisch)

| Schicht | Entscheidung |
|---------|--------------|
| Framework | **Nuxt 4**, **SPA-only** im MVP (kein SSR) |
| Sprache | TypeScript |
| Styling | Tailwind CSS |
| Komponenten | shadcn-vue |
| State | Pinia |
| API | OpenAPI-generierter Client |
| Karussell | Embla Carousel |
| Icons | Lucide |
| Terminal | xterm.js |

**Nicht:** Vuetify, Quasar, Element Plus, Vuex, GraphQL, Electron.

---

## 5. Frontend-Architektur

### 5.1 Prinzipien

1. API-driven — Docker/Traefik nur über Backend  
2. **SSE** für Metriken, Jobs, Status (`/events`)  
3. **WebSocket** nur Terminal  
4. Compose-Generierung serverseitig ([architecture.md](./architecture.md) §6)

### 5.2 Routing (MVP)

| Route | Priorität | Layout |
|-------|-----------|--------|
| `/login` | P0 | auth |
| `/` | P0 | default (Dashboard) |
| `/store` | P0 | default |
| `/store/custom` | P0 | default |
| `/stacks/[id]` | P0 | default |
| `/stacks/[id]/terminal` | P0 | minimal |
| `/settings` | P1 | default |
| `/containers` | P2 | default |

Route-Guards: unauthenticated → `/login`. MVP: nur Rolle `admin` — keine Operator-Einschränkungen nötig.

### 5.3 State

Server-State in Pinia; Session via HttpOnly Cookie; Live-Updates über **einen** SSE-Channel (`/events`).

### 5.4 Ordnerstruktur (Vorschlag)

```
frontend/
├── app/
│   ├── layouts/
│   │   ├── default.vue
│   │   └── auth.vue
│   ├── pages/
│   │   index.vue
│   │   login.vue
│   │   store/index.vue
│   │   store/custom.vue
│   │   stacks/[id].vue
│   │   stacks/[id]/terminal.vue
│   │   settings.vue
│   │   containers.vue
│   ├── components/
│   │   dashboard/
│   │   store/
│   │   stacks/
│   │   ui/
│   └── composables/
│       useAuth.ts
│       useEvents.ts
│       useMetrics.ts
├── lib/api/
└── assets/
```

---

## 6. Komponenten-Inventar (MVP)

| Komponente | Verwendung |
|------------|------------|
| `SidebarWidgets` | Uhr, CpuRamRings, StorageCard |
| `SearchBar` | Dashboard + Store |
| `JobCarousel` | Installations-Fortschritt (ohne Autoplay) |
| `AppTile` | Dashboard App-Sektion |
| `ExternalAppTile` | Fremde Container (P2) |
| `FeaturedCarousel` | Store oben |
| `CategoryFilter` | Store |
| `AppCard` | Store Grid |
| `InstallDialog` | Subdomain + Env-Vorschau `{sub}.{main_domain}` |
| `SetupWizard` | Admin + `main_domain` + Panel-Subdomain |
| `StackHeader` | Name, Status, Aktionen, URL |
| `ServiceRow` | Pro Service in Stack |
| `LogPanel` | Scroll + Stream |
| `TerminalView` | xterm + WS |
| `YamlEditor` | Custom Install |

---

## 7. API-Anbindung

| UI-Bereich | Endpunkte |
|------------|-----------|
| Setup | `POST /auth/setup` mit `main_domain`, `panel_subdomain` |
| Login | `POST /auth/login`, `GET /auth/status` |
| Metriken | `GET /metrics/host/stream` |
| Jobs | `GET /jobs`, SSE `job.*` |
| Apps (Dashboard) | `GET /stacks?source=catalog` |
| External Apps | `GET /containers?managed=false&exposed=true` |
| Store | `GET /catalog/featured`, `GET /catalog/apps` |
| Install | `POST /stacks` mit `subdomain` |
| Terminal | `POST /terminal/sessions`, WS |

Fehler: RFC 7807 → Toast oder Inline.

---

## 8. Domains in der UI

Nach Setup zeigt die UI überall die **Hauptdomain** (`example.com`).  
Install-Dialog: Subdomain-Feld + Live-Vorschau `https://{subdomain}.{main_domain}`.

---

## 9. MVP-Checkliste

- [ ] Nuxt SPA + Tailwind + shadcn-vue  
- [ ] OpenAPI-Client  
- [ ] Setup-Wizard (Admin + `main_domain`) + Login  
- [ ] Dashboard (Widgets, SSE, Karussell)  
- [ ] App Store + Install-Dialog  
- [ ] Stack-Detail + Logs + Terminal  
- [ ] Custom Install (YAML)  
- [ ] Responsive + A11y (Radix/shadcn)

---

## 10. Zusammenfassung

CasaOS-Optik, Nuxt-4-SPA, SSE + Terminal-WS, Subdomains unter **`MAIN_DOMAIN`**. Nächster Schritt: `api/openapi.yaml`.
