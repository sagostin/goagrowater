# Agrowater Database Backup Scripts

Scripts for backing up and restoring the Agrowater PostgreSQL database with PostGIS.

## Prerequisites

- PostgreSQL 15 with PostGIS client tools (`pg_dump`, `pg_restore`)
- Docker Compose (for `backup.docker.sh`)
- Access to the database via `DATABASE_URL` or environment

## Scripts

### `backup.sh`

Creates a compressed PostgreSQL backup using `pg_dump` with custom format.

**Usage:**
```bash
# Default backup with auto-generated filename
./scripts/backup.sh

# Custom filename
./scripts/backup.sh my_custom_backup.sql.gz
```

**Features:**
- Custom PostgreSQL format (compressed, supports parallel restore)
- Automatic gzip compression for `.gz` files
- Keeps only the 10 most recent backups (rotation)
- Stores backups in `./backups/` directory

**Environment Variables:**
- `DATABASE_URL` - Connection string (default: `postgres://agrowater:agrowater@localhost:5432/agrowater`)
- `BACKUP_DIR` - Backup directory (default: `./backups`)

---

### `restore.sh`

Restores a PostgreSQL backup with confirmation prompt.

**Usage:**
```bash
./scripts/restore.sh scripts/backups/agrowater_backup_20260414_120000.sql.gz
```

**Features:**
- Confirmation prompt before overwriting
- Automatic decompression for `.gz` files
- Uses `--clean --if-exists` for safe restoration

**Warning:** This will overwrite the current database!

---

### `backup.docker.sh`

Runs backup inside the Docker Compose environment. Useful when PostgreSQL is only accessible via Docker or for CI/CD pipelines.

**Usage:**
```bash
# Default backup
./scripts/backup.docker.sh

# Custom filename
./scripts/backup.docker.sh my_backup_$(date +%Y%m%d).sql.gz
```

**Features:**
- Same interface as `backup.sh`
- Runs `pg_dump` inside the `postgres` container
- No local PostgreSQL installation required

---

## Docker Compose Backup Service

A `backup` service is available in `docker/docker-compose.yml` for manual backups:

```bash
# Run a backup using the Docker service
docker compose -f docker/docker-compose.yml run --rm backup

# With custom filename
docker compose -f docker/docker-compose.yml run --rm backup custom_name.sql.gz
```

**Enable the maintenance profile:**
```bash
docker compose -f docker/docker-compose.yml --profile maintenance up -d backup
```

---

## Examples

### Daily Backup via Cron

```bash
# Add to crontab (daily at 2am)
0 2 * * * cd /path/to/goagrowater && ./scripts/backup.sh >> /var/log/agrowater-backup.log 2>&1
```

### Restore from Backup

```bash
# List available backups
ls -la scripts/backups/

# Restore a specific backup
./scripts/restore.sh scripts/backups/agrowater_backup_20260414_120000.sql.gz
```

### Docker-only Backup (CI/CD)

```bash
# In CI/CD pipeline
docker compose -f docker/docker-compose.yml run --rm backup
```

### Manual Docker Backup

```bash
# Using the backup.docker.sh script
./scripts/backup.docker.sh

# Or using docker compose directly
docker compose -f docker/docker-compose.yml exec -T postgres \
    pg_dump "postgres://agrowater:agrowater@localhost:5432/agrowater" \
    --no-owner --no-acl --format=custom | gzip > backups/backup_$(date +%Y%m%d_%H%M%S).sql.gz
```

---

## Backup Format

Backups use PostgreSQL's **custom dump format** (`--format=custom`):
- Compressed by default
- Supports parallel restoration
- Can be inspected with `pg_restore --list`

To list contents of a backup:
```bash
pg_restore --list backups/agrowater_backup_20260414_120000.sql.gz
```

---

## Troubleshooting

**"Connection refused" errors:**
- Ensure PostgreSQL is running: `docker compose -f docker/docker-compose.yml up -d postgres`
- Check `DATABASE_URL` environment variable

**Permission denied:**
- Ensure the `backups/` directory is writable
- Run `mkdir -p backups && chmod +x scripts/*.sh`

**Backup file is empty:**
- Check database connectivity
- Verify `pg_dump` version matches server version
