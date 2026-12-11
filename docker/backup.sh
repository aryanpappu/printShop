#!/bin/sh
# PostgreSQL backups for the Chhapo Docker stack.
#
# Runs inside the `backup` service of docker-compose.yml (a postgres:16 image,
# so pg_dump matches the server), which mounts ./backups at /backups:
#
#   docker compose run --rm backup                 # dump now
#   docker compose run --rm backup list            # show the dumps
#   docker compose run --rm backup restore chhapo-20261211T020000Z.dump
#
# Dumps use pg_dump's custom format (compressed, restorable with pg_restore).
# Dumps older than BACKUP_KEEP_DAYS (default 14) are deleted after each new
# dump. See "Operations" in README.md for scheduling and restoring.
set -eu

BACKUP_DIR="${BACKUP_DIR:-/backups}"
KEEP_DAYS="${BACKUP_KEEP_DAYS:-14}"

# libpq reads PGHOST, PGUSER, PGPASSWORD and PGDATABASE from the environment.
: "${PGHOST:?set PGHOST}" "${PGUSER:?set PGUSER}" "${PGDATABASE:?set PGDATABASE}"

wait_for_db() {
    tries=0
    until pg_isready -q; do
        tries=$((tries + 1))
        if [ "$tries" -ge 30 ]; then
            echo "chhapo-backup: the database at $PGHOST isn't answering" >&2
            exit 1
        fi
        sleep 1
    done
}

dump() {
    mkdir -p "$BACKUP_DIR"
    wait_for_db

    stamp="$(date -u +%Y%m%dT%H%M%SZ)"
    file="$BACKUP_DIR/chhapo-$stamp.dump"
    partial="$file.partial"

    # Write to a temporary name first so a failed dump never looks complete.
    pg_dump --format=custom --compress=6 --no-owner --no-privileges --file="$partial"
    mv "$partial" "$file"
    echo "chhapo-backup: wrote $file ($(du -h "$file" | cut -f1))"

    if [ "$KEEP_DAYS" -gt 0 ] 2>/dev/null; then
        find "$BACKUP_DIR" -maxdepth 1 -name 'chhapo-*.dump' -type f -mtime +"$KEEP_DAYS" -print -delete |
            sed 's/^/chhapo-backup: deleted old dump /'
    fi
}

restore() {
    name="${1:-}"
    if [ -z "$name" ]; then
        echo "usage: docker compose run --rm backup restore <file in ./backups>" >&2
        exit 2
    fi
    case "$name" in
        /*) file="$name" ;;
        *) file="$BACKUP_DIR/$(basename "$name")" ;;
    esac
    if [ ! -f "$file" ]; then
        echo "chhapo-backup: no such dump: $file" >&2
        exit 1
    fi

    wait_for_db
    echo "chhapo-backup: restoring $file into $PGDATABASE on $PGHOST"
    # --clean --if-exists drops each object before recreating it, so the
    # database ends up exactly as it was when the dump was taken.
    pg_restore --clean --if-exists --no-owner --no-privileges --single-transaction --dbname="$PGDATABASE" "$file"
    echo "chhapo-backup: restore finished"
}

case "${1:-dump}" in
    dump) dump ;;
    restore) shift; restore "$@" ;;
    list) ls -lh "$BACKUP_DIR"/chhapo-*.dump 2>/dev/null || echo "chhapo-backup: no dumps in $BACKUP_DIR" ;;
    *)
        echo "usage: chhapo-backup [dump|list|restore <file>]" >&2
        exit 2
        ;;
esac
