#!/bin/bash
#
# Agrowater Docker Backup Script
# Runs pg_dump inside the docker compose environment
#

set -euo pipefail

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKUP_DIR="${BACKUP_DIR:-./backups}"
MAX_BACKUPS=10

# Parse arguments (same as backup.sh)
BACKUP_FILENAME="${1:-agrowater_backup_$(date +%Y%m%d_%H%M%S).sql.gz}"

# Ensure backup directory exists on host
mkdir -p "$BACKUP_DIR"

# Validate filename
if [[ -z "$BACKUP_FILENAME" ]]; then
    echo "ERROR: Backup filename cannot be empty" >&2
    exit 1
fi

BACKUP_PATH="${BACKUP_DIR}/${BACKUP_FILENAME}"

echo "Creating backup via Docker: $BACKUP_PATH" >&2

# Determine compression method
if [[ "$BACKUP_FILENAME" == *.gz ]]; then
    # Run pg_dump in postgres container, pipe through gzip to host
    docker compose -f "${SCRIPT_DIR}/../docker/docker-compose.yml" exec -T postgres \
        pg_dump "postgres://agrowater:agrowater@localhost:5432/agrowater" \
            --no-owner --no-acl --format=custom \
        | gzip > "$BACKUP_PATH"
else
    docker compose -f "${SCRIPT_DIR}/../docker/docker-compose.yml" exec -T postgres \
        pg_dump "postgres://agrowater:agrowater@localhost:5432/agrowater" \
            --no-owner --no-acl --format=custom \
        > "$BACKUP_PATH"
fi

echo "Backup created successfully: $BACKUP_PATH" >&2

# Rotate old backups
echo "Rotating backups (keeping $MAX_BACKUPS most recent)..." >&2

ls -t "$BACKUP_DIR"/agrowater_backup_*.sql.gz "$BACKUP_DIR"/agrowater_backup_*.sql 2>/dev/null \
    | tail -n +$((MAX_BACKUPS + 1)) \
    | xargs -r rm --

echo "Rotation complete" >&2
echo "Backup file: $BACKUP_PATH" >&2
