#!/bin/bash
# Entrypoint for the Chhapo image.
#
#   serve        (default) run migrations/seeders if asked, then serve HTTP
#   queue        run the queue worker
#   scheduler    run the task scheduler (schedule:work)
#   healthcheck  exit 0 when GET /up answers 200
#   healthcheck queue|scheduler
#                exit 0 when that container's heartbeat file was written in
#                the last HEARTBEAT_MAX_AGE seconds (default 300); the
#                scheduler writes both every minute (see support/heartbeat)
#   <anything>   passed straight to the binary, e.g. `migrate --force`,
#                `db:seed`, `key:generate --show`, `queue:restart`
set -euo pipefail

cd "${APP_BASE_PATH:-/app}"
APP=./app

# Large uploads are spooled to TMPDIR. docker-compose.yml points it into the
# storage volume, since the container's own filesystem is read-only.
if [ -n "${TMPDIR:-}" ]; then
    mkdir -p "$TMPDIR" 2>/dev/null || true
fi

# In production Laravel only answers requests for the host in APP_URL, so the
# health check sends that host.
app_host() {
    h="${APP_URL:-http://localhost}"
    h="${h#*://}"
    h="${h%%/*}"
    h="${h%%:*}"
    printf '%s' "${h:-localhost}"
}

require_key() {
    if [ -z "${APP_KEY:-}" ]; then
        echo "chhapo: APP_KEY is not set. Generate one with:" >&2
        echo "  docker compose run --rm --no-deps app key:generate --show" >&2
        echo "and set APP_KEY=<that value> in .env" >&2
        exit 1
    fi
}

is_true() {
    case "$(printf '%s' "${1:-}" | tr '[:upper:]' '[:lower:]')" in
        1|true|yes|on) return 0 ;;
        *) return 1 ;;
    esac
}

cmd="${1:-serve}"

case "$cmd" in
    serve)
        require_key
        if is_true "${RUN_MIGRATIONS:-false}"; then
            echo "chhapo: running migrations"
            "$APP" migrate --force
        fi
        # The public demo needs its shop and logins, so DEMO_MODE seeds too.
        if is_true "${RUN_SEEDERS:-false}" || is_true "${DEMO_MODE:-false}"; then
            echo "chhapo: seeding (idempotent)"
            "$APP" db:seed --force
        fi
        echo "chhapo: serving on ${SERVER_HOST:-0.0.0.0}:${SERVER_PORT:-8000}"
        exec "$APP"
        ;;
    queue)
        require_key
        shift
        exec "$APP" queue:work "$@"
        ;;
    scheduler)
        # Runs due scheduled tasks (such as uploads:prune) at the start of
        # every minute, in place of a cron entry for `schedule:run`.
        require_key
        shift
        exec "$APP" schedule:work "$@"
        ;;
    healthcheck)
        if [ -n "${2:-}" ]; then
            case "$2" in
                queue|scheduler) ;;
                *) echo "chhapo: unknown heartbeat: $2" >&2; exit 2 ;;
            esac
            beat="storage/framework/heartbeats/$2"
            if [ ! -f "$beat" ]; then
                echo "chhapo: no $2 heartbeat yet" >&2
                exit 1
            fi
            age=$(( $(date +%s) - $(stat -c %Y "$beat") ))
            if [ "$age" -gt "${HEARTBEAT_MAX_AGE:-300}" ]; then
                echo "chhapo: last $2 heartbeat was ${age}s ago" >&2
                exit 1
            fi
            exit 0
        fi
        # No curl in the image: speak just enough HTTP over bash's /dev/tcp.
        exec 3<>"/dev/tcp/127.0.0.1/${SERVER_PORT:-8000}" || exit 1
        printf 'GET /up HTTP/1.0\r\nHost: %s\r\nConnection: close\r\n\r\n' "$(app_host)" >&3
        IFS= read -r -t 3 status <&3 || exit 1
        exec 3<&-
        case "$status" in
            "HTTP/"*" 200"*) exit 0 ;;
            *) echo "chhapo: /up answered: ${status%$'\r'}" >&2; exit 1 ;;
        esac
        ;;
    *)
        exec "$APP" "$@"
        ;;
esac
