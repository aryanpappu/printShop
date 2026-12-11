#
# Chhapo production image.
#
#   1. assets  - builds the Inertia/React frontend into public/build with Node.
#   2. build   - compiles the Laravel for Go application into one static binary.
#   3. runtime - a small Debian image that runs the binary as a non-root user.
#
# Build:  docker build -t chhapo .
# Run:    see docker-compose.yml (the app needs PostgreSQL and an APP_KEY).

ARG NODE_VERSION=22
ARG GO_VERSION=1.27

# ---------------------------------------------------------------------------
# 1. Frontend assets
# ---------------------------------------------------------------------------
FROM node:${NODE_VERSION}-bookworm-slim AS assets
WORKDIR /src

COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --no-audit --no-fund

# Vite reads the TypeScript sources, the HTML view, and its config.
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

# ---------------------------------------------------------------------------
# 2. Go binary
# ---------------------------------------------------------------------------
FROM golang:${GO_VERSION}-bookworm AS build
WORKDIR /src

# Download modules first so they're cached between code changes.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

# Views, migrations and seeders are embedded in the binary; the built assets
# in public/build are not, so the runtime stage copies them separately.
COPY . .

ENV CGO_ENABLED=0 GOOS=linux
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/app .

# ---------------------------------------------------------------------------
# 3. Runtime
# ---------------------------------------------------------------------------
FROM debian:bookworm-slim AS runtime

# The binary is static, so the runtime needs no packages: take CA roots (for
# outgoing HTTPS such as mail, SMS or S3) and time zone data from the build
# image instead of running apt-get.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /usr/share/zoneinfo /usr/share/zoneinfo

ARG UID=10001
ARG GID=10001
RUN groupadd --gid ${GID} chhapo \
    && useradd --uid ${UID} --gid chhapo --home-dir /home/chhapo --create-home --shell /usr/sbin/nologin chhapo

WORKDIR /app

# The binary must start in the directory that holds public/ and storage/.
COPY --from=build /out/app /app/app
COPY --from=assets /src/public /app/public
COPY --chown=chhapo:chhapo storage /app/storage
COPY docker/entrypoint.sh /usr/local/bin/chhapo-entrypoint
RUN chmod 0755 /usr/local/bin/chhapo-entrypoint \
    && mkdir -p /app/storage/app/private /app/storage/app/public \
       /app/storage/framework/sessions /app/storage/framework/heartbeats \
       /app/storage/framework/tmp /app/storage/logs \
    && chown -R chhapo:chhapo /app/storage

ENV APP_ENV=production \
    APP_DEBUG=false \
    APP_BASE_PATH=/app \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    LOG_CHANNEL=stderr \
    HOME=/home/chhapo

USER chhapo
EXPOSE 8000
VOLUME ["/app/storage"]

HEALTHCHECK --interval=15s --timeout=3s --start-period=20s --retries=5 \
    CMD ["chhapo-entrypoint", "healthcheck"]

ENTRYPOINT ["chhapo-entrypoint"]
CMD ["serve"]
