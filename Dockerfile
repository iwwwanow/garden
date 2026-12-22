# One file for CI and two runtime images:
#   docker build --secret id=npm_token,env=NODE_AUTH_TOKEN --target test .           — typecheck/lint/unit + go vet/test
#   docker build --secret id=npm_token,env=NODE_AUTH_TOKEN --target server-runtime . — garden-server (Go API + SQLite)
#   docker build --secret id=npm_token,env=NODE_AUTH_TOKEN --target circle-runtime . — garden-circle (React SPA static)
# @iwwwanow/eslint-config comes from GitHub Packages; token is a BuildKit secret and never lands in a layer.

FROM oven/bun:1.4.2 AS web-base
WORKDIR /app/apps/circle

FROM web-base AS web-deps
COPY apps/circle/package.json apps/circle/bun.lock apps/circle/bunfig.toml apps/circle/.npmrc ./
RUN --mount=type=secret,id=npm_token \
    export NODE_AUTH_TOKEN="$(cat /run/secrets/npm_token 2>/dev/null)"; \
    bun install --frozen-lockfile

FROM golang:1.26.2-bookworm AS server-build
WORKDIR /app
ARG APP_VERSION=dev
ENV CGO_ENABLED=0
COPY apps/server/go.mod apps/server/go.sum ./
RUN go mod download
COPY apps/server ./
RUN go build -trimpath -ldflags="-s -w -X main.version=${APP_VERSION}" -o /out/server ./cmd/server

FROM web-deps AS web-build
ARG APP_VERSION=dev
COPY apps/circle ./
RUN APP_VERSION="${APP_VERSION}" bun run build

FROM oven/bun:1.4.2 AS test
COPY --from=golang:1.26.2-bookworm /usr/local/go /usr/local/go
ENV PATH="/usr/local/go/bin:${PATH}" CGO_ENABLED=0 GOTOOLCHAIN=local
WORKDIR /app
COPY apps/circle/package.json apps/circle/bun.lock apps/circle/bunfig.toml apps/circle/.npmrc ./apps/circle/
RUN --mount=type=secret,id=npm_token \
    export NODE_AUTH_TOKEN="$(cat /run/secrets/npm_token 2>/dev/null)"; \
    cd apps/circle && bun install --frozen-lockfile
COPY apps/circle ./apps/circle
RUN cd apps/circle && bun run typecheck && bun run lint && bun run test
COPY apps/server/go.mod apps/server/go.sum ./apps/server/
RUN cd apps/server && go mod download
COPY apps/server ./apps/server
RUN cd apps/server && go vet ./... && go test ./...

FROM alpine:3.23.6 AS server-runtime
WORKDIR /app
RUN addgroup -g 1000 garden \
    && adduser -D -u 1000 -G garden -h /app garden \
    && mkdir -p /data \
    && chown 1000:1000 /data
COPY --from=server-build /out/server /app/server
ENV HOST=127.0.0.1 \
    PORT=8098 \
    APP_ENV=production \
    DB_PATH=/data/garden.db
USER 1000:1000
EXPOSE 8098
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -q -O /dev/null "http://127.0.0.1:${PORT}/healthz" || exit 1
CMD ["/app/server"]

FROM caddy:2.11.7-alpine AS circle-runtime
# upstream caddy binary carries file capability cap_net_bind_service; with cap_drop: [ALL] + no-new-privileges
# exec fails with EPERM ("operation not permitted"). The container listens on 127.0.0.1:8099, capability not needed.
RUN setcap -r /usr/bin/caddy
COPY --from=web-build /app/apps/circle/dist /srv
COPY deploy/circle/Caddyfile /etc/caddy/Caddyfile
ENV CIRCLE_ADDR=127.0.0.1:8099 \
    HOME=/tmp \
    XDG_CONFIG_HOME=/tmp/caddy/config \
    XDG_DATA_HOME=/tmp/caddy/data
USER 65534:65534
EXPOSE 8099
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD wget -q -O /dev/null "http://127.0.0.1:8099/" || exit 1
CMD ["caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]
