# Agrowater — Irrigation Design Platform

Open-source (BSL 1.1) web platform for irrigation engineers and agricultural planners. Design orchard irrigation systems with full hydraulic calculations, equipment path planning, and water budgeting.

## Features

- **Map-based parcel editor** — Draw or import parcels via GeoJSON/KML on OpenStreetMap
- **Crop database** — 22 crops with FAO water requirements (apples, cherries, grapes, almonds, hops, etc.)
- **Soil types** — 10 soil profiles with water holding capacity and compaction risk
- **Row auto-layout** — Auto-generates row spacing based on crop + equipment + slope
- **Equipment registry** — 8 pre-seeded tractor/sprayer profiles + custom workspace equipment
- **Irrigation design engine** — Drip, micro-sprinkler, impact sprinkler, center pivot
- **Hydraulic calculations** — Hazen-Williams/Darcy-Weisbach pipe sizing, pump head, TDH
- **Water budgeting** — Live weather from Open-Meteo API (FAO Penman-Monteith ET₀)
- **Standards** — Configurable ASABE/FAO/ISO calculation standards
- **Multi-language** — English, Chinese (中文), Spanish (Español)
- **Collaboration** — Role-based workspaces, project invites, share links
- **Self-hosted** — Docker Compose with PostgreSQL + PostGIS + MinIO

## Stack

| Layer | Technology |
|-------|------------|
| Frontend | Vue 3 + TypeScript + Vite + Tailwind CSS |
| Backend | Go + Fiber |
| Database | PostgreSQL 15 + PostGIS 3 |
| Calc Engine | Go package `pkg/irrigation` (BSL) |
| Maps | Leaflet + OpenStreetMap |
| Auth | JWT |
| Deployment | Docker Compose |

## Quick Start

### Prerequisites
- Docker & Docker Compose
- Go 1.21+ (for local dev)
- Node 20+ (for frontend dev)

### Run with Docker

```bash
cp .env.example .env
docker compose -f docker/docker-compose.yml up
```

- API: http://localhost:8080
- Frontend: http://localhost:3000

### Run locally (development)

```bash
# Backend
cd backend && go run cmd/server/main.go

# Frontend (new terminal)
cd frontend && npm install && npm run dev
```

### Environment variables

```bash
DATABASE_URL=postgres://agrowater:agrowater@localhost:5432/agrowater?sslmode=disable
JWT_SECRET=change-me
PORT=8080
CORS_ORIGINS=http://localhost:3000
```

## Project Structure

```
backend/
├── cmd/server/main.go          # Entry point
├── internal/
│   ├── config/                 # Env configuration
│   ├── database/               # PostgreSQL + PostGIS migrations + seed data
│   ├── auth/                   # JWT generation/validation
│   ├── middleware/             # Auth + RBAC middleware
│   ├── models/                # Domain models
│   └── handlers/              # HTTP handlers
└── pkg/
    └── irrigation/            # PUBLIC CALC ENGINE (BSL)
        ├── irrigation.go       # Design pipeline, water demand
        ├── layout.go          # Row auto-layout, compaction assessment
        ├── climate.go         # Open-Meteo weather, ET₀, climate zones
        └── hydraulic/         # Pipe sizing, pump, emitter

frontend/
├── src/
│   ├── views/                 # Login, Dashboard, MapEditor, DesignWorkspace, etc.
│   ├── stores/                # Pinia (auth, project, irrigation)
│   ├── router/               # Vue Router
│   ├── i18n/                 # EN/ZH/ES translations
│   └── components/          # Map, design, shared components
```

## API

Base URL: `/api/v1`

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | /auth/register | — | Register user |
| POST | /auth/login | — | Login |
| GET | /workspaces | JWT | List workspaces |
| POST | /projects | JWT | Create project |
| POST | /projects/:id/parcels | JWT | Draw parcel |
| POST | /projects/:id/parcels/import-geojson | JWT | Import GeoJSON |
| GET | /crops | — | List crop database |
| GET | /soils | — | List soil types |
| GET | /equipment | — | List equipment library |
| POST | /projects/:id/design/:pid | JWT | Run irrigation design |
| POST | /projects/:id/water-budget/weather | JWT | Fetch live weather (Open-Meteo) |

## Calc Engine (`pkg/irrigation`)

```go
import "github.com/agrowater/backend/pkg/irrigation"

// Set standard (FAO, ASABE, or ISO)
irrigation.SetStandard(irrigation.FAO)

// Run design
design := irrigation.NewDesign(areaSqM, crop, soil, climate)
result, err := design.Run(irrigation.DefaultParams)

// Auto-suggest system type
sysType := irrigation.AutoSuggestSystem(crop, slopeDegrees, "well")

// Row layout
layout := irrigation.ComputeRowLayout(irrigation.LayoutInput{...})

// Weather (Open-Meteo)
client := irrigation.NewOpenMeteoClient()
weather, _ := client.FetchWeather(lat, lng, "2024-01-01", "2024-12-31")
climate := irrigation.ComputeClimateData(weather)
```

## Licensing

- **Core engine (`pkg/irrigation`)** — BSL 1.1 (Business Source License)
- **Everything else** — MIT / Apache 2.0
- Commercial use of the calc engine restricted for 2 years from release
- AGPL + commercial license available for enterprise/embedded use

## Status

Early development — v0 scaffold complete. See `SPEC.md` for full roadmap.

## Contributing

Contributions welcome. By contributing, you agree your contributions are licensed under the project's license terms.
