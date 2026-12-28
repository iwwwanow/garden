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
ENV CIRCLE_PORT=8099 \
    HOME=/tmp \
    XDG_CONFIG_HOME=/tmp/caddy/config \
    XDG_DATA_HOME=/tmp/caddy/data
USER 65534:65534
EXPOSE 8099
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD wget -q -O /dev/null "http://127.0.0.1:8099/" || exit 1
CMD ["caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]

# Sphere WASM client: pinned Emscripten 7.0.5, pinned CMake/Ninja and raylib 6.2 source build.
FROM emscripten/emsdk:7.0.5 AS sphere-build
ARG CMAKE_VERSION=4.5.2
ARG CMAKE_SHA256=0a00a79ae6bf9f829d9b88a9b1a770db7a5d6fc188cc18cdec698916ec9c257a
ARG NINJA_VERSION=1.13.2
ARG NINJA_SHA256=5749cbc4e668273514150a80e387a957f933c6ed3f5f11e03fb30955e2bbead6
RUN set -eux; \
    curl -fsSL -o /tmp/cmake.tar.gz "https://github.com/Kitware/CMake/releases/download/v${CMAKE_VERSION}/cmake-${CMAKE_VERSION}-linux-x86_64.tar.gz"; \
    echo "${CMAKE_SHA256}  /tmp/cmake.tar.gz" | sha256sum -c -; \
    mkdir -p /opt/cmake; \
    tar -xzf /tmp/cmake.tar.gz -C /opt/cmake --strip-components=1; \
    ln -s /opt/cmake/bin/cmake /usr/local/bin/cmake; \
    ln -s /opt/cmake/bin/ctest /usr/local/bin/ctest; \
    ln -s /opt/cmake/bin/cpack /usr/local/bin/cpack; \
    curl -fsSL -o /tmp/ninja.zip "https://github.com/ninja-build/ninja/releases/download/v${NINJA_VERSION}/ninja-linux.zip"; \
    echo "${NINJA_SHA256}  /tmp/ninja.zip" | sha256sum -c -; \
    unzip -q /tmp/ninja.zip -d /opt/ninja; \
    ln -s /opt/ninja/ninja /usr/local/bin/ninja; \
    rm -f /tmp/cmake.tar.gz /tmp/ninja.zip; \
    cmake --version; \
    ninja --version
WORKDIR /src/apps/client.sphere
COPY apps/client.sphere/scripts ./scripts
RUN chmod +x scripts/build-raylib.sh scripts/build-rmlui.sh scripts/fetch-json.sh && ./scripts/build-raylib.sh web && ./scripts/build-rmlui.sh web && ./scripts/fetch-json.sh
COPY apps/client.sphere ./
RUN emcmake cmake --preset web && cmake --build build-web

FROM caddy:2.11.7-alpine AS sphere-runtime
RUN setcap -r /usr/bin/caddy
COPY --from=sphere-build /src/apps/client.sphere/build-web/sphere_web.html /src/apps/client.sphere/build-web/sphere_web.js /src/apps/client.sphere/build-web/sphere_web.wasm /src/apps/client.sphere/build-web/sphere_web.data /srv/
COPY deploy/sphere/Caddyfile /etc/caddy/Caddyfile
ENV SPHERE_PORT=8100 \
    HOME=/tmp \
    XDG_CONFIG_HOME=/tmp/caddy/config \
    XDG_DATA_HOME=/tmp/caddy/data
USER 65534:65534
EXPOSE 8100
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD wget -q -O /dev/null "http://127.0.0.1:${SPHERE_PORT}/" || exit 1
CMD ["caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]
