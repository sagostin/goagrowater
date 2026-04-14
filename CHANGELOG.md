# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-04-14

### Added
- **Authentication**: JWT-based auth with httpOnly cookies and Bearer token support
- **Workspaces**: Multi-tenant workspace management with role-based access (owner/admin/engineer/viewer/client)
- **Projects**: Project CRUD with climate zones and settings
- **Parcels**: GeoJSON/KML import/export, PostGIS geometry storage, slope analysis
- **Crop Database**: 35 pre-seeded crops with FAO water requirements (Kc values, root depths)
- **Soil Database**: 17 soil types with water holding capacity and infiltration rates
- **Equipment Registry**: 16 pre-seeded tractor/sprayer/harvester profiles
- **Irrigation Design Engine**: Drip, micro-sprinkler, impact sprinkler, center pivot calculations
- **Hydraulic Calculations**: Hazen-Williams/Darcy-Weisbach pipe sizing, pump head, TDH
- **Water Budgeting**: Open-Meteo weather integration, ET₀ calculations, daily water balance
- **Row Auto-Layout**: Equipment-based row spacing, headland calculation, compaction assessment
- **File Storage**: S3/MinIO integration for project file uploads
- **Multi-language**: English, Chinese, Spanish translations
- **Docker Compose**: Full local development environment with PostgreSQL, MinIO, API, Frontend
- **Kubernetes/Helm**: Production deployment manifests

### Security
- Password hashing with bcrypt
- Parameterized SQL queries (SQL injection protected)
- Config validation fails startup if secrets missing in production
- OAuth secrets now properly loaded from environment variables
- Email format and password strength validation on registration

### Fixed
- CreateShareLink: `expiresAt` parameter now correctly saved
- logActivity: Errors now logged instead of silently ignored
- OAuth: Empty secrets no longer passed to OAuth client

### Changed
- Auth tokens now set as httpOnly cookies (with Bearer fallback)
- CORS credentials support enabled

## [0.0.1] - 2026-03-30

### Added
- Initial project scaffolding
- Basic REST API structure
- Vue 3 frontend with Leaflet map integration