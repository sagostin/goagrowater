# Agrowater — Irrigation Design Platform

## Overview

Agrowater is an open-source (BSL 1.1) web platform for irrigation engineers and agricultural planners to design orchard and crop irrigation systems. Users define land parcels via map drawing or GIS import, assign crops, configure equipment, and receive automated irrigation system designs with full hydraulic calculations.

**Target users:** Irrigation engineers, agricultural consultants, orchard owners, farming cooperatives.

---

## Stack

| Layer | Technology |
|-------|------------|
| Frontend | Vue 3 (TypeScript) + Vite + Pinia + Vue I18n |
| Backend | Go 1.24 with Fiber |
| Database | PostgreSQL 15 + PostGIS 3 |
| Maps | Leaflet + OpenStreetMap (primary); custom WMS/mbtiles for enterprise |
| Auth | JWT + OAuth2 (Google/GitHub); workspace-scoped RBAC |
| Calc Engine | Go package `github.com/agrowater/irrigation` (BSL, publicly exported) |
| Storage | S3-compatible (RustFS on self-hosted; AWS/GCS on cloud) |
| Deployment | Docker Compose (self-hosted); Kubernetes Helm (enterprise) |
| Licensing | BSL 1.1 (open core, commercial use restricted 2 years); AGPL + commercial for embedded/enterprise |

---

## Recent Changes (v0.1.0)

### Security Updates (2026-04-14)

- **Config Validation**: `JWT_SECRET`, S3 credentials now validated at startup; fails in production if using defaults
- **Auth Tokens**: httpOnly cookies with `Secure` flag in production, `SameSite=Lax`, Bearer token fallback
- **OAuth**: Properly loads `OAUTH_GOOGLE_SECRET` and `OAUTH_GITHUB_SECRET` from environment
- **Input Validation**: Email format validation, password min 8 chars, role enum validation
- **Error Handling**: Activity log failures now logged instead of silently ignored

### API Updates

- **OpenAPI Spec**: Full REST API documented in `docs/api/openapi.yaml`
- **Pagination**: List endpoints now accept `?limit=` and `?offset=` query params
- **Response Consistency**: All endpoints return consistent JSON wrapper format

### Architecture Changes

- Repository pattern removed (was defined but unused)
- Rate limiter note: in-memory implementation; use Redis-backed for multi-instance deployments

---

## Domain Model

### Workspace

A workspace represents an organization (e.g., an engineering firm or farm cooperative).

```
Workspace {
  ID, Name, Slug, Logo, Plan (free/pro/enterprise)
  Settings JSONB  // features flags, branding, etc.
  CreatedAt, UpdatedAt
}
```

**Roles per workspace:**
- `owner` — full control, billing
- `admin` — manage members, projects
- `engineer` — create/edit projects
- `viewer` — read-only access
- `client` — invited per project, no workspace access

### Project

A project is a contained design unit — typically one farm or orchard.

```
Project {
  ID, WorkspaceID, Name, Description
  Location Point // centroid lat/lng
  Bounds Geometry // multi-polygon of all parcels
  ClimateZone string
  Settings JSONB  // standard preference, units, etc.
  CreatedBy, CreatedAt, UpdatedAt
}

ProjectMember {
  ProjectID, UserID, Role (editor/commenter/view_only)
  InvitedBy, InvitedAt, AcceptedAt
}

ProjectShareLink {
  ID, ProjectID, Token, PasswordHash, ExpiresAt
  CreatedBy, CreatedAt
}
```

### Parcel

A parcel is a polygon of land within a project, assigned a crop and irrigation system.

```
Parcel {
  ID, ProjectID, Name
  Geometry Polygon  // PostGIS
  AreaSqM float64   // computed
  PerimeterM float64
  ElevationM float  // average elevation
  SlopeDegrees float
  SlopeAspectDegrees float  // 0-360, direction of steepest descent
  SoilTypeID uuid
  CropID uuid
  IrrigationSystemID uuid
  CreatedAt, UpdatedAt
}

CropAssignment {
  ParcelID, CropID
  Density plants_per_ha
  SpacingM { row, plant }  // between rows, between plants
  EstablishedYear int
  PlannedReplaceYear int
}
```

### Crop

```
Crop {
  ID, Name, NameZh, NameEs  // multi-language
  Category (tree_fruit/berry/grape/vegetable/grain/other)
  RootDepthCm, EffectiveRootDepthCm
  KcValues JSONB  // crop coefficients by growth stage {stage: kc}
  PeakETmm_day float
  WaterRequirementMM_season float
  AllowableDeficit float  // MAD %
  RowSpacingMinM, RowSpacingMaxM
  PlantSpacingMinM, PlantSpacingMaxM
  ToleratesDrought bool
  FrostTolerance int  // °C
  Tags []string
}

SoilType {
  ID, Name, NameZh, NameEs
  Texture (sand/silt/clay/loam/sandy_loam/etc)
  BulkDensity g/cm³
  FieldCapacity volumetric %
  WiltingPoint volumetric %
  AvailableWaterMM_m  // computed
  InfiltrationRatemm_h float
  CompactionRisk (low/medium/high/very_high)
  HydraulicConductivity m/day
}
```

### Irrigation System

```
IrrigationSystemType {
  ID, Name  // drip/micro_sprinkler/impact_sprinkler/center_pivot/surface
  Description
}

IrrigationSystem {
  ID, ParcelID
  SystemTypeID
  DesignParameters JSONB  // pressure, emitter rate, spacing, etc.
  WaterSourceID uuid
  FilterID uuid, PumpID uuid
  MainlineID uuid, SubmainID uuid
  DesignFlowRateL_h, DesignPressurekPa
}

IrrigationComponent {
  ID, ProjectID, Category (pipe/valve/emitter/filter/pump/fitting)
  Name, Manufacturer, Model
  Specs JSONB  // varies by category
  UnitCostUSD, Unit (m/unit/l/unit/etc)
  References JSONB  // standards, datasheets
}
```

### Equipment

```
EquipmentProfile {
  ID, WorkspaceID
  Name, Type (tractor/sprayer/harvester/platform/wind_machine/custom)
  WidthM, LengthM, HeightM
  MinTurnRadiusM
  WheelTrackM  // spacing between wheels
  GroundPressurekPa
  AttachmentWidthM  // e.g., sprayer boom width
  IsCustom bool
}

ProjectEquipment {
  ProjectID, EquipmentProfileID, ParcelID  // optional parcel scope
}
```

### Field Paths

```
FieldPath {
  ID, ProjectID, ParcelID
  Type (row/headland/access_road/service_path/fire_break/drainage)
  Geometry LineString/Polygon
  WidthM float
  Purpose string
  EquipmentProfileID  // recommended equipment for this path
  UsageCount int  // for compaction modeling
}
```

---

## Irrigation Calc Engine — `pkg/irrigation`

Public Go package `github.com/agrowater/irrigation`, BSL 1.1.

### Package Structure

```
irrigation/
├── doc.go              // license, usage, standards notice
├── crop.go             // CropProfile, water requirements
├── soil.go             // SoilProfile, water holding
├── climate.go          // ClimateZone, ET calculation (FAO Penman-Monteith)
├── design.go           // IrrigationDesign, DesignParams, AutoSuggest
├── hydraulic/
│   ├── pipe.go         // pipe sizing, Hazen-Williams friction
│   ├── pump.go         // pump head required, power consumption
│   ├── emitter.go      // emitter discharge, pressure compensated
│   ├── losses.go       // fitting losses, total dynamic head
├── standards/
│   ├── asabe.go        // ASABE S-523, S-572, etc.
│   ├── fao.go          // FAO 56 (ET), FAO 24 (friction), FAO 29
│   └── iso.go          // ISO 9919 (drip emitters), ISO/ASABE standards
└── export/
    ├── pdf.go          // design report PDF
    ├── csv.go          // material list CSV
    └── geojson.go      // parcel/design GeoJSON export
```

### Standards

Configurable per project:

| Standard | Region | Use |
|----------|--------|-----|
| `ASABE` | North America | Emitter standards, pipe dims, sprinkler specs |
| `FAO` | Global | ET₀ Penman-Monteith, crop coefficients, friction |
| `ISO` | Global | Drip emitter performance, pipe dimensions |
| `AS/NZS` | Australia/NZ | Regional variant (future) |

```
irrigation.SetStandard(irrigation.FAO)
irrigation.SetStandard(irrigation.ASABE)
irrigation.SetStandard(irrigation.ISO)
```

### Water Budgeting

Two modes per project:

**Mode 1 — Static (user-provided):**
- User inputs: rainfall mm/month, ETo mm/month, soil available water mm/m
- System computes: monthly demand = CropET − Rainfall − SoilStorage

**Mode 2 — Live Weather (Open-Meteo API, no key required):**
- Pull daily/weekly ETo and rainfall for parcel centroid
- FAO Penman-Monteith ET₀ calculation
- Seasonal water balance tracking

```
DailyWaterBalance {
  Date
  CropETmm, Rainfallmm, SoilStorageMM
  AppliedIrrigationmm
  DeficitMM, ExcessMM
}
```

### Hydraulic Design Pipeline

```
Input: ParcelGeometry, CropAssignment, SoilType, Equipment[], WaterSource
Output: IrrigationSystemDesign

1. Compute peak daily water demand:  CropET_max × Area / Application Efficiency
2. Auto-suggest irrigation type: drip if high-value fruit, impact if frost protection needed, etc.
3. Layout: row spacing from crop + equipment width, emitter spacing from crop spacing
4. Zone division: max lateral length from pressure/flow constraints
5. Pipe sizing:  main → submain → lateral (Hazen-Williams, max velocity 1.5 m/s)
6. Fitting loss table (std 12)
7. Total Dynamic Head = elevation + friction + emitter pressure + safety margin
8. Pump selection: flow + head, motor power, NPSH check
9. Filter sizing: mesh based on emitter type, backwash interval
10. Material list: pipes (m by size), emitters (units), fittings (count), valves, pump, filter
11. Cost estimate: unit cost × quantities
```

### Row Auto-Layout Engine

```
AutoLayout(parcel, crop, equipment[], slope, soil, aspect) → RowLayout

Inputs weighted:
  - Slope direction (primary) → rows follow contours to reduce erosion
  - Equipment turn radius → headland width minimum
  - Drainage → rows follow natural drainage patterns
  - Sun aspect → N-S rows maximize sun on both sides for apples/cherries
  - Equipment efficiency → longer rows = fewer headland turns

Output:
  RowDirectionDegrees float
  RowSpacingM float
  PlantSpacingM float
  HeadlandWidthM float
  SuggestedIrrigationSystem IrrigationSystemType
  Warnings []string
  GeoJSON Geometry  // row polygons
```

---

## API Design

REST API at `/api/v1/*`, authenticated via JWT Bearer token.

### Workspaces

```
POST   /workspaces
GET    /workspaces
GET    /workspaces/:id
PATCH  /workspaces/:id
DELETE /workspaces/:id

POST   /workspaces/:id/members
GET    /workspaces/:id/members
PATCH  /workspaces/:id/members/:uid
DELETE /workspaces/:id/members/:uid
```

### Projects

```
POST   /projects
GET    /projects
GET    /projects/:id
PATCH  /projects/:id
DELETE /projects/:id

POST   /projects/:id/share          → create share link
GET    /projects/:id/share          → list share links
DELETE /projects/:id/share/:link-id
```

### Parcels

```
POST   /projects/:id/parcels
GET    /projects/:id/parcels
GET    /projects/:id/parcels/:pid
PATCH  /projects/:id/parcels/:pid
DELETE /projects/:id/parcels/:pid

POST   /projects/:id/parcels/import-geojson
POST   /projects/:id/parcels/import-kml
GET    /projects/:id/parcels/:pid/export-geojson
```

### Crops

```
GET    /crops              → public crop database
GET    /crops/:id
POST   /crops              → workspace-specific custom crop
```

### Soils

```
GET    /soils              → public soil database
GET    /soils/:id
```

### Irrigation Design

```
GET    /projects/:id/parcels/:pid/design
POST   /projects/:id/parcels/:pid/design  → run design engine
GET    /projects/:id/parcels/:pid/design/pipe-sizing
GET    /projects/:id/parcels/:pid/design/materials
GET    /projects/:id/parcels/:pid/design/export-pdf
GET    /projects/:id/parcels/:pid/design/export-csv
```

### Water Budget

```
GET    /projects/:id/water-budget
GET    /projects/:id/water-budget/daily
POST   /projects/:id/water-budget/weather  → fetch live weather for centroid
```

### Equipment

```
GET    /equipment          → public equipment library
POST   /equipment          → workspace custom equipment
GET    /equipment/:id
PATCH  /equipment/:id
DELETE /equipment/:id
```

### Field Paths

```
POST   /projects/:id/paths
GET    /projects/:id/paths
PATCH  /projects/:id/paths/:path-id
DELETE /projects/:id/paths/:path-id
```

---

## Frontend

### Views

| View | Purpose |
|------|---------|
| `Login` | Auth: email/password + OAuth2 (Google, GitHub) |
| `Dashboard` | Workspace overview: recent projects, activity |
| `ProjectList` | Grid of projects with search/filter |
| `ProjectDetail` | Project overview: parcels, equipment, collaborators |
| `MapEditor` | Full-screen map with draw/import tools |
| `DesignWorkspace` | Parcel detail: crop assignment, irrigation design, water budget |
| `Settings` | Workspace settings, members, billing (cloud) |

### Key Components

**Map (`/components/map/`)**
- `MapView.vue` — Leaflet map, tile layer switching, zoom controls
- `DrawTools.vue` — polygon/polyline/marker toolbar, import buttons
- `ParcelLayer.vue` — renders parcels as colored polygons with labels
- `TileSources.vue` — OSM / WMS URL input / mbtiles selector
- `CompactionHeatmap.vue` — soil compaction overlay
- `PathLayer.vue` — renders rows, headlands, access roads

**Design (`/components/design/`)**
- `CropEditor.vue` — crop selection, density/spacing inputs
- `IrrigationTypeSelector.vue` — card-based system type picker
- `PipeSizer.vue` — pipe table with calculated sizes
- `WaterBudget.vue` — daily/weekly water balance chart
- `AdvancedSliders.vue` — expert-mode: pressure, velocity, fitting K values
- `RowLayout.vue` — auto-layout controls, direction slider, warnings
- `EquipmentSelector.vue` — multi-select equipment per parcel
- `MaterialList.vue` — computed materials with costs

**Shared**
- `ShareDialog.vue` — invite by email, generate/link share link
- `RoleGate.vue` — hide/disable UI based on role
- `DataExport.vue` — PDF/CSV/GeoJSON export buttons
- `StandardPicker.vue` — ASABE/FAO/ISO selector

### i18n

Languages: `en`, `zh`, `es` (lazy-loaded)
```
/i18n/
  en.json
  zh.json
  es.json
  index.ts
```

### State (Pinia)

```
authStore      — user session, JWT, role
projectStore   — active project, parcels
mapStore       — tile source, drawn features, viewport
irrigationStore — design params, calc results
equipmentStore — selected equipment, compaction model
uiStore        — sidebar state, modals, toasts
```

---

## Self-Hosted / Enterprise

### Docker Compose

```
services:
  postgres:
    image: postgis/postgis:15-3.3
    environment: POSTGRES_PASSWORD, POSTGRES_DB
    volumes: pgdata:/var/lib/postgresql/data
  rustfs:
    image: rustfs/rustfs
    command: server /data --console-address ":9001"
    volumes: rustfsdata:/data
  api:
    build: ./backend
    ports: ["8080:8080"]
    depends_on: [postgres, rustfs]
    env_file: .env
  frontend:
    build: ./frontend
    ports: ["3000:80]
    depends_on: [api]
```

### Offline Capability

- OSM tile tiles downloadable as `.mbtiles` via `brouter` or similar
- Custom WMS URL input for enterprise tile servers
- Weather calcs: static mode (no API), or self-hosted weather service
- No external telemetry, analytics, or phone-home

### Helm Chart (Enterprise)

- StatefulSet for Postgres with PVC
- Deployment for API + Frontend
- Ingress with TLS
- Secrets management via Vault or K8s secrets
- HorizontalPodAutoscaler for API

---

## v1 Build Phases

### Phase 1 — Foundation
1. Go API scaffold + Fiber + env config
2. PostgreSQL + PostGIS migrations
3. Auth: JWT + workspace + RBAC
4. Vue scaffold + routing + Pinia + i18n
5. Project CRUD

### Phase 2 — Map & Parcels
6. Leaflet + OSM map view
7. Polygon drawing tool
8. GeoJSON/KML import/export
9. PostGIS area/perimeter calculation
10. Multi-parcel per project

### Phase 3 — Crop, Soil & Equipment
11. Crop database (20-30 crops, multi-language)
12. Soil type database
13. Equipment registry (pre-seeded + custom)
14. Row auto-layout engine
15. Headland auto-generation
16. Access road + service path tools
17. Compaction toggle + heatmap

### Phase 4 — Water & Irrigation
18. Water budget calculator (static mode)
19. Live weather API (Open-Meteo)
20. Irrigation component library
21. Auto-suggest system type
22. Layout tool: rows → emitters → laterals → mains
23. Hydraulic engine: pipe sizing, TDH, pump head
24. Material list + cost estimate

### Phase 5 — Collaboration
25. Project invite system
26. Share links + password + expiry
27. Activity log
28. Role-based UI gating

### Phase 6 — Output
29. PDF design report
30. CSV material list
31. Advanced sliders (expert mode)
32. Standard selection per project

### Phase 7 — Self-Hosted
33. Docker Compose
34. MinIO local storage
35. Offline tile setup guide
36. Helm chart

---

## Open Questions

1. Email for invites — assume SMTP available or integrate with Resend/SendGrid?
2. Material pricing — static reference data, user CSV, or live API?
3. Burn pile / fire break — planning only or GPS guidance export?
4. Frost wind machine setback rules — follow local fire code or general best practice?
5. Drainage / swales — separate from irrigation design or integrated path type?
6. Sprayer boom clearance validation — flag if row spacing < boom width?
