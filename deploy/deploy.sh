#!/usr/bin/env bash
# Build Chhapo here and deploy it to a server over SSH.
#
# Two kinds of server are supported:
#
#   DEPLOY_MODE=systemd  (default) The server runs the binary under a systemd
#                        unit. This script builds the frontend and a Linux
#                        binary, copies them with rsync, runs the migrations,
#                        restarts the unit and waits for /ready.
#   DEPLOY_MODE=compose  The server runs docker-compose.yml from a checkout of
#                        this repository. This script copies the source,
#                        rebuilds the image there, migrates and restarts.
#
# Settings come from the environment (or deploy/.env.deploy, which is not
# committed):
#
#   DEPLOY_HOST      required  SSH target, e.g. deploy@shop.example.com
#   DEPLOY_PATH      required  directory on the server, e.g. /srv/chhapo
#   DEPLOY_URL       required  public address to check, e.g. https://shop.example.com
#   DEPLOY_MODE      systemd | compose                        (default systemd)
#   DEPLOY_SERVICE   systemd unit to restart                  (default chhapo)
#   DEPLOY_WORKERS   more units to restart, space separated   (default "chhapo-queue chhapo-scheduler")
#   GOARCH           target CPU: arm64 or amd64               (default arm64)
#   DEPLOY_SSH_OPTS  extra ssh options, e.g. "-p 2222"
#   DEPLOY_DRY_RUN   set to 1 to print the commands without running them
#
# For systemd mode the server needs, in DEPLOY_PATH: the .env with
# APP_ENV=production, and units whose WorkingDirectory is DEPLOY_PATH and
# whose ExecStart is DEPLOY_PATH/app (and `app queue:work`,
# `app schedule:work` for the workers). The unit's user must be able to
# write DEPLOY_PATH/storage. The SSH user needs sudo for systemctl.
#
# Examples:
#   DEPLOY_HOST=deploy@203.0.113.10 DEPLOY_PATH=/srv/chhapo \
#     DEPLOY_URL=https://print.example.com deploy/deploy.sh
#   GOARCH=amd64 DEPLOY_MODE=compose ... deploy/deploy.sh
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/.." && pwd)"
cd "$root"

if [ -f "$here/.env.deploy" ]; then
    # shellcheck disable=SC1091
    set -a; . "$here/.env.deploy"; set +a
fi

: "${DEPLOY_HOST:?Set DEPLOY_HOST, e.g. deploy@shop.example.com}"
: "${DEPLOY_PATH:?Set DEPLOY_PATH, e.g. /srv/chhapo}"
: "${DEPLOY_URL:?Set DEPLOY_URL, e.g. https://shop.example.com}"
DEPLOY_MODE="${DEPLOY_MODE:-systemd}"
DEPLOY_SERVICE="${DEPLOY_SERVICE:-chhapo}"
DEPLOY_WORKERS="${DEPLOY_WORKERS:-chhapo-queue chhapo-scheduler}"
GOARCH="${GOARCH:-arm64}"
DEPLOY_SSH_OPTS="${DEPLOY_SSH_OPTS:-}"

case "$DEPLOY_PATH" in
    /*) ;;
    *) echo "deploy: DEPLOY_PATH must be an absolute path" >&2; exit 2 ;;
esac
case "$DEPLOY_MODE" in
    systemd|compose) ;;
    *) echo "deploy: DEPLOY_MODE must be systemd or compose" >&2; exit 2 ;;
esac

run() {
    echo "+ $*"
    if [ "${DEPLOY_DRY_RUN:-}" != "1" ]; then
        "$@"
    fi
}

# shellcheck disable=SC2086
remote() {
    run ssh $DEPLOY_SSH_OPTS "$DEPLOY_HOST" "$@"
}

rsync_to() {
    run rsync -az --delete -e "ssh $DEPLOY_SSH_OPTS" "$@"
}

wait_ready() {
    echo "deploy: waiting for $DEPLOY_URL/ready"
    if [ "${DEPLOY_DRY_RUN:-}" = "1" ]; then
        return 0
    fi
    for _ in $(seq 1 30); do
        if curl -fsS --max-time 5 "$DEPLOY_URL/ready" >/dev/null; then
            echo "deploy: $DEPLOY_URL is ready"
            return 0
        fi
        sleep 2
    done
    echo "deploy: $DEPLOY_URL/ready did not answer 200 within a minute" >&2
    return 1
}

q() { printf '%q' "$1"; }

if [ "$DEPLOY_MODE" = "compose" ]; then
    # Copy the source (not dependencies or build output) and rebuild there.
    rsync_to \
        --exclude .git --exclude node_modules --exclude public/build \
        --exclude storage --exclude backups --exclude .env --exclude 'deploy/.env.deploy' \
        ./ "$DEPLOY_HOST:$DEPLOY_PATH/"
    remote "cd $(q "$DEPLOY_PATH") && docker compose build && docker compose up -d"
    wait_ready
    exit 0
fi

echo "deploy: building the frontend"
run npm ci --no-audit --no-fund
run npm run build

echo "deploy: building the linux/$GOARCH binary"
mkdir -p "$root/deploy/out"
run env CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" \
    go build -trimpath -ldflags="-s -w" -o "$root/deploy/out/app" .

# The new binary goes up under another name and replaces the old one in a
# single rename, so a crash mid-copy never leaves a half-written binary.
remote "mkdir -p $(q "$DEPLOY_PATH/public") $(q "$DEPLOY_PATH/storage")"
rsync_to "$root/public/" "$DEPLOY_HOST:$DEPLOY_PATH/public/"
run rsync -az -e "ssh $DEPLOY_SSH_OPTS" "$root/deploy/out/app" "$DEPLOY_HOST:$DEPLOY_PATH/app.new"

echo "deploy: migrating and restarting"
remote "cd $(q "$DEPLOY_PATH") && chmod 0755 app.new && ./app.new migrate --force && mv app.new app"
# shellcheck disable=SC2086
remote "sudo systemctl restart $(q "$DEPLOY_SERVICE") $DEPLOY_WORKERS"

wait_ready
