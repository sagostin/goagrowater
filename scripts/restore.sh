#!/bin/bash
#
# Agrowater Database Restore Script
# Restores a PostgreSQL backup with confirmation prompt
#

set -euo pipefail

# Configuration
DATABASE_URL="${DATABASE_URL:-postgres://agrowater:agrowater@localhost:5432/agrowater}"

# Validate arguments
if [[ $# -lt 1 ]]; then
    echo "Usage: $0 <backup_filename>" >&2
    echo "Example: $0 scripts/backups/agrowater_backup_20260414_120000.sql.gz" >&2
    exit 1
fi

BACKUP_PATH="$1"

# Validate backup file exists
if [[ ! -f "$BACKUP_PATH" ]]; then
    echo "ERROR: Backup file not found: $BACKUP_PATH" >&2
    exit 1
fi

# Prompt for confirmation
echo "WARNING: This will overwrite the current database." >&2
read -p "Continue with restore from '$BACKUP_PATH'? (yes/no): " confirm >&2

if [[ "$confirm" != "yes" ]]; then
    echo "Restore cancelled" >&2
    exit 0
fi

echo "Starting restore from: $BACKUP_PATH" >&2

# Determine restoration method based on file extension
if [[ "$BACKUP_PATH" == *.gz ]]; then
    echo "Decompressing and restoring..." >&2
    gunzip -c "$BACKUP_PATH" | pg_restore "$DATABASE_URL" --clean --if-exists --no-owner --no-acl
else
    echo "Restoring..." >&2
    pg_restore "$DATABASE_URL" --clean --if-exists --no-owner --no-acl < "$BACKUP_PATH"
fi

echo "Restore completed successfully" >&2
