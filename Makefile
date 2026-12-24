.PHONY: dev server circle typecheck lint test build sphere sphere-web image-test image-server image-circle image-sphere

# Start dev stack (server + circle, SQLite in apps/server/data)
dev:
	docker compose up

# Run Go server locally with hot-reload
server:
	cd apps/server && air

# Run React client (circle) locally
circle:
	cd apps/circle && bun run dev

# Client checks
typecheck:
	cd apps/circle && bun run typecheck

lint:
	cd apps/circle && bun run lint

# Server + client tests
test:
	cd apps/server && go vet ./... && go test ./...
	cd apps/circle && bun run typecheck && bun run lint && bun run test

build:
	cd apps/server && go build ./...
	cd apps/circle && bun run build

# Build and run 3D client (sphere, native)
sphere:
	$(MAKE) -C apps/client.sphere native-run

# Build 3D web client (sphere, WASM)
sphere-web:
	$(MAKE) -C apps/client.sphere web

# Docker targets; NODE_AUTH_TOKEN is exported by the caller
image-test:
	docker build --secret id=npm_token,env=NODE_AUTH_TOKEN --target test .

image-server:
	docker build --secret id=npm_token,env=NODE_AUTH_TOKEN --target server-runtime -t garden-server .

image-circle:
	docker build --secret id=npm_token,env=NODE_AUTH_TOKEN --target circle-runtime -t garden-circle .

image-sphere:
	docker build --target sphere-runtime -t garden-sphere .
