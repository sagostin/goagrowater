# Contributing to Agrowater

Thank you for your interest in contributing to Agrowater!

## Development Setup

### Prerequisites

- Go 1.24+
- Node.js 20+
- PostgreSQL 15+ with PostGIS 3
- Docker & Docker Compose (for local development)

### Quick Start (Docker)

```bash
# Clone the repository
git clone https://github.com/agrowater/agrowater.git
cd goagrowater

# Copy environment configuration
cp .env.example .env

# Start all services
cd docker && docker-compose up -d

# API available at http://localhost:8080
# Frontend available at http://localhost:3000
```

### Local Development (Without Docker)

#### Backend

```bash
cd backend

# Install dependencies
go mod download

# Run migrations and seed data
go run cmd/server/main.go

# API runs on http://localhost:8080
```

#### Frontend

```bash
cd frontend

# Install dependencies
npm install

# Start dev server
npm run dev

# Frontend runs on http://localhost:3000
```

#### Database

```bash
# Create PostgreSQL database with PostGIS extension
psql -U postgres -c "CREATE EXTENSION IF NOT EXISTS postgis;"

# Update .env with your DATABASE_URL
```

### Environment Variables

| Variable | Description | Required |
|----------|-------------|----------|
| `DATABASE_URL` | PostgreSQL connection string | Yes |
| `JWT_SECRET` | Secret for JWT signing | Yes |
| `JWT_EXPIRES_H` | Token expiry in hours (default: 72) | No |
| `S3_ACCESS_KEY` | S3/MinIO access key | No |
| `S3_SECRET_KEY` | S3/MinIO secret key | No |
| `OAUTH_GOOGLE` | Google OAuth client ID | No |
| `OAUTH_GOOGLE_SECRET` | Google OAuth client secret | No |
| `OAUTH_GITHUB` | GitHub OAuth client ID | No |
| `OAUTH_GITHUB_SECRET` | GitHub OAuth client secret | No |

## Project Structure

```
agrowater/
├── backend/
│   ├── cmd/server/          # Application entry point
│   ├── internal/
│   │   ├── auth/            # JWT authentication
│   │   ├── config/          # Configuration management
│   │   ├── database/        # DB connection, migrations, seeds
│   │   ├── handlers/         # HTTP request handlers
│   │   ├── middleware/      # Auth, rate limiting
│   │   └── models/          # Domain models
│   └── pkg/
│       ├── email/           # Email client
│       ├── irrigation/      # Irrigation calculation engine
│       │   ├── hydraulic/   # Pipe sizing, pump calculations
│       │   ├── standards/   # ASABE, FAO, ISO references
│       │   └── export/     # PDF/CSV/GeoJSON export
│       ├── oauth/           # OAuth2 integration
│       └── storage/         # S3/MinIO storage
├── frontend/
│   ├── src/
│   │   ├── components/      # Vue components
│   │   ├── views/           # Page views
│   │   ├── stores/          # Pinia stores
│   │   ├── router/           # Vue Router config
│   │   └── i18n/            # Translations (en, zh, es)
│   └── ...
├── docker/                  # Docker configuration
├── docs/                    # Documentation
└── k8s/                     # Kubernetes manifests
```

## Making Changes

### 1. Create a Branch

```bash
git checkout -b feature/your-feature-name
# or
git checkout -b fix/your-bug-fix
```

### 2. Code Style

- Go: Follow `go fmt` and `go vet` conventions
- Frontend: Follow existing Vue/TypeScript patterns, run `npm run lint`

### 3. Commit

```bash
git add .
git commit -m "feat: add new feature"
git commit -m "fix: resolve bug"
```

Commit types: `feat`, `fix`, `docs`, `style`, `refactor`, `test`, `chore`

### 4. Push & Create PR

```bash
git push origin feature/your-feature-name
```

Open a Pull Request on GitHub with a clear description.

## Testing

### Backend Tests

```bash
cd backend
go test ./...
```

### Frontend Tests

```bash
cd frontend
npm test
```

### Running Full Test Suite

```bash
# Backend
cd backend && go test ./...

# Frontend
cd frontend && npm test
```

## API Development

### Adding a New Endpoint

1. Add handler in `backend/internal/handlers/handlers.go`
2. Register route in `Register()` function
3. Add request/response types if needed
4. Add tests in `backend/internal/handlers/handlers_test.go`
5. Document in `docs/api/openapi.yaml`

### Testing with cURL

```bash
# Register
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123","name":"Test User"}'

# Login
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# List Crops (public)
curl http://localhost:8080/api/v1/crops
```

## Irrigation Calculation Engine

The `pkg/irrigation` package is licensed under BSL 1.1. See `backend/pkg/irrigation/LICENSE` for details.

Key components:
- `irrigation.go`: Main design pipeline
- `layout.go`: Row auto-layout algorithm
- `climate.go`: ET₀ and weather calculations
- `hydraulic/`: Pipe sizing, pump, emitter calculations
- `standards/`: ASABE, FAO, ISO standards references

## Questions?

- Open an issue on GitHub
- Check the [SPEC.md](./SPEC.md) for architecture details