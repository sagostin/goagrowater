#!/bin/bash
#
# Agrowater Database Backup Script
# Creates a compressed PostgreSQL backup with automatic rotation
#

set -euo pipefail

# Configuration
BACKUP_DIR="${BACKUP_DIR:-./backups}"
DATABASE_URL="${DATABASE_URL:-postgres://agrowater:agrowater@localhost:5432/agrowater}"
MAX_BACKUPS=10

# Parse arguments
BACKUP_FILENAME="${1:-agrowater_backup_$(date +%Y%m%d_%H%M%S).sql.gz}"

# Ensure backup directory exists
mkdir -p "$BACKUP_DIR"

# Validate filename is not empty
if [[ -z "$BACKUP_FILENAME" ]]; then
    echo "ERROR: Backup filename cannot be empty" >&2
    exit 1
fi

BACKUP_PATH="${BACKUP_DIR}/${BACKUP_FILENAME}"

echo "Creating backup: $BACKUP_PATH" >&2

# Determine if we should compress based on file extension
if [[ "$BACKUP_FILENAME" == *.gz ]]; then
    # pg_dump with gzip compression
    pg_dump "$DATABASE_URL" --no-owner --no-acl --format=custom | gzip > "$BACKUP_PATH"
else
    # Uncompressed custom format
    pg_dump "$DATABASE_URL" --no-owner --no-acl --format=custom > "$BACKUP_PATH"
fi

echo "Backup created successfully: $BACKUP_PATH" >&2

# Rotate old backups, keeping only the most recent MAX_BACKUPS
echo "Rotating backups (keeping $MAX_BACKUPS most recent)..." >&2

# List backups by modification time (newest first), skip the just-created one, delete the rest
ls -t "$BACKUP_DIR"/agrowater_backup_*.sql.gz "$BACKUP_DIR"/agrowater_backup_*.sql 2>/dev/null \
    | tail -n +$((MAX_BACKUPS + 1)) \
    | xargs -r rm --

echo "Rotation complete" >&2
echo "Backup file: $BACKUP_PATH" >&2
