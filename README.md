# Agrowater — Irrigation Design Platform

Open-source (BSL 1.1) web platform for irrigation engineers and agricultural planners. Design orchard irrigation systems with full hydraulic calculations, equipment path planning, compaction risk assessment, and water budgeting.

## Features

- **Map-based parcel editor** — Draw or import parcels via GeoJSON/KML on OpenStreetMap
- **Crop database** — 35 crops with FAO water requirements (Kc values, root depths, row spacing)
- **Soil types** — 17 soil profiles with water holding capacity, infiltration rates, compaction risk
- **Equipment registry** — 16 pre-seeded tractor/sprayer/harvester profiles + custom workspace equipment
- **Row auto-layout** — Auto-generates row spacing based on crop + equipment + slope, with headland calculation
- **Compaction risk assessment** — Equipment-induced soil compaction risk per zone
- **Irrigation design engine** — Drip, micro-sprinkler, impact sprinkler, center pivot systems
- **Hydraulic calculations** — Hazen-Williams pipe sizing, pump head, Total Dynamic Head (TDH)
- **Water budgeting** — Live weather from Open-Meteo API (FAO Penman-Monteith ET₀), daily water balance
- **Standards** — Configurable ASABE/FAO/ISO calculation standards
- **Multi-language** — English, Chinese (中文), Spanish (Español)
- **Collaboration** — Role-based workspaces (owner/admin/engineer/viewer/client), project invites, share links
- **Self-hosted** — Docker Compose with PostgreSQL + PostGIS + RustFS
- **Cloud-native** — Kubernetes / Helm deployment manifests

## Stack

| Layer | Technology |
|-------|------------|
| Frontend | Vue 3 + TypeScript + Vite + Tailwind CSS + Pinia |
| Backend | Go 1.24+ with Fiber |
| Database | PostgreSQL 15 + PostGIS 3 |
| Calc Engine | Go package `pkg/irrigation` (BSL 1.1) |
| Maps | Leaflet + OpenStreetMap |
| Auth | JWT with httpOnly cookies + OAuth2 (Google/GitHub) |
| Storage | S3-compatible (RustFS self-hosted; AWS/GCS cloud) |
| Deployment | Docker Compose, Kubernetes Helm |

## Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.24+ (for local backend dev)
- Node 20+ (for frontend dev)
- PostgreSQL 15 + PostGIS 3 (if not using Docker)

### Run with Docker

```bash
cp .env.example .env
cd docker && docker-compose up -d
```

- API: http://localhost:8080
- Frontend: http://localhost:3000

### Run locally (development)

```bash
# Backend
cd backend && go mod download && go run cmd/server/main.go

# Frontend (new terminal)
cd frontend && npm install && npm run dev
```

## Environment Variables

```bash
# Required
DATABASE_URL=postgres://agrowater:agrowater@localhost:5432/agrowater?sslmode=disable
JWT_SECRET=change-me-to-a-long-random-string-in-production

# Server
PORT=8080
ENVIRONMENT=development
CORS_ORIGINS=http://localhost:3000,http://localhost:5173

# S3/RustFS Storage
S3_ENDPOINT=localhost:9000
S3_ACCESS_KEY=rustfsadmin
S3_SECRET_KEY=rustfsadmin
S3_BUCKET=agrowater

# OAuth2 (optional)
OAUTH_GOOGLE=
OAUTH_GOOGLE_SECRET=
OAUTH_GITHUB=
OAUTH_GITHUB_SECRET=

# SMTP (optional, for email invites)
SMTP_HOST=
SMTP_PORT=587
SMTP_USER=
SMTP_PASS=
```

> **Security**: In production (`ENVIRONMENT=production`), the server will fail to start if `JWT_SECRET` or S3 credentials are left at default/insecure values.

## Project Structure

```
agrowater/
├── backend/
│   ├── cmd/server/main.go          # Entry point
│   └── internal/
│       ├── config/                 # Env configuration + validation
│       ├── database/               # PostgreSQL + PostGIS migrations + seed data
│       ├── auth/                   # JWT generation/validation
│       ├── middleware/             # Auth, RBAC, rate limiting, request ID, logging
│       ├── models/                 # Domain models
│       └── handlers/               # HTTP handlers (REST API)
│   └── pkg/
│       ├── irrigation/             # PUBLIC CALC ENGINE (BSL 1.1)
│       │   ├── irrigation.go       # Design pipeline, water demand, pipe sizing
│       │   ├── layout.go          # Row auto-layout, compaction assessment
│       │   ├── climate.go         # Open-Meteo weather, ET₀, climate zones
│       │   ├── hydraulic/         # Pipe sizing, pump calculations
│       │   ├── standards/         # ASABE, FAO, ISO references
│       │   └── export/            # PDF/CSV/GeoJSON export
│       ├── oauth/                  # OAuth2 integration (Google, GitHub)
│       ├── storage/               # S3/RustFS storage client
│       └── email/                 # SMTP email client
├── frontend/
│   └── src/
│       ├── views/                 # Page components
│       ├── stores/               # Pinia stores (auth, project, irrigation, equipment, map, ui)
│       ├── router/               # Vue Router
│       ├── i18n/                 # EN/ZH/ES translations
│       └── components/           # Map, design, shared components
├── docker/                       # Docker Compose configuration
├── k8s/                         # Kubernetes manifests + Helm chart
├── docs/
│   └── api/openapi.yaml         # Full REST API specification
├── SPEC.md                      # Architecture & domain model
├── CHANGELOG.md                 # Version history
└── CONTRIBUTING.md             # Dev setup & contribution guide
```

## API

Full REST API documented in [`docs/api/openapi.yaml`](docs/api/openapi.yaml).

Base URL: `/api/v1`

### Authentication

All protected endpoints require either:
- `Authorization: Bearer <token>` header
- `token` httpOnly cookie (set automatically on login/register)

### Key Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | /auth/register | — | Register user |
| POST | /auth/login | — | Login (sets httpOnly cookie) |
| POST | /auth/refresh | JWT | Refresh JWT token |
| GET | /auth/me | JWT | Get current user |
| GET | /workspaces | JWT | List user's workspaces |
| POST | /workspaces | JWT | Create workspace |
| GET | /projects | JWT | List projects (paginated) |
| POST | /projects | JWT | Create project |
| GET | /projects/:id/parcels | JWT | List parcels (paginated) |
| POST | /projects/:id/parcels | JWT | Create parcel |
| POST | /projects/:id/parcels/import-geojson | JWT | Import GeoJSON parcels |
| POST | /projects/:id/parcels/:pid/design | JWT | Run irrigation design |
| GET | /projects/:id/water-budget | JWT | Get water budget |
| POST | /projects/:id/water-budget/weather | JWT | Fetch live weather (Open-Meteo) |
| GET | /crops | — | List crop database (public) |
| GET | /soils | — | List soil types (public) |
| GET | /equipment | — | List equipment profiles (public) |
| GET | /irrigation-system-types | — | List system types (public) |

### Pagination

List endpoints support pagination via query parameters:

```
GET /workspaces?limit=50&offset=0
GET /projects?limit=20&offset=20
GET /projects/:id/parcels?limit=100&offset=0
```

Response includes metadata:
```json
{
  "workspaces": [...],
  "limit": 50,
  "offset": 0
}
```

## Calc Engine (`pkg/irrigation`)

The irrigation calculation engine is publicly licensed under BSL 1.1.

```go
import "github.com/agrowater/backend/pkg/irrigation"

// Set standard (FAO, ASABE, or ISO)
irrigation.SetStandard(irrigation.FAO)

// Run design
design := irrigation.NewDesign(areaSqM, crop, soil, climate)
result, err := design.Run(irrigation.DefaultParams)

// Row layout with equipment constraints
layout := irrigation.ComputeRowLayout(irrigation.LayoutInput{
    ParcelAreaSqM:      10000,
    ParcelPerimeterM:     400,
    SlopeDegrees:         5.0,
    SlopeAspectDegrees:   180,
    Crop:                crop,
    Equipment:           equipment,
})

// Compaction risk assessment
risks := irrigation.AssessCompactionRisk(soil, equipment, usageCount)

// Water budget (FAO-56 methodology)
budget := irrigation.ComputeWaterBudget(rainfallMm, etcMm, soilStorageMm)
```

### Standards

- **FAO** — Food and Agriculture Organization (default, global)
- **ASABE** — American Society of Agricultural and Biological Engineers (North America)
- **ISO** — International Organization for Standardization

## Testing

```bash
# Backend
cd backend && go test ./...

# Frontend
cd frontend && npm test
```

Current test coverage:
- Backend: handlers (validation, auth, JWT), irrigation engine (calculations, layout, compaction)
- Frontend: auth role logic, email/password validation

## Documentation

- [`SPEC.md`](SPEC.md) — Architecture, domain model, roadmap
- [`CHANGELOG.md`](CHANGELOG.md) — Version history
- [`CONTRIBUTING.md`](CONTRIBUTING.md) — Dev setup, project structure, PR process
- [`docs/api/openapi.yaml`](docs/api/openapi.yaml) — Full REST API specification

## Licensing

- **Core engine (`pkg/irrigation`)** — BSL 1.1 (Business Source License)
- **Everything else** — MIT / Apache 2.0
- Commercial use of the calc engine restricted for 2 years from initial release
- AGPL + commercial license available for enterprise/embedded use

See [`LICENSE`](LICENSE) for full terms.

## Contributing

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for development setup, project structure, and contribution guidelines.
