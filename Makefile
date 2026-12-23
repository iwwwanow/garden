.PHONY: dev dev-db server circle sphere sphere-web migrate-up migrate-down

# Start full stack (postgres + server + circle)
dev:
	docker compose up

# Start only postgres (useful for local server dev)
dev-db:
	docker compose up postgres

# Run Go server locally with hot-reload
server:
	cd apps/server.cube && air

# Run 2D client (circle) locally
circle:
	cd apps/client.circle && pnpm dev

# Build and run 3D client (sphere, native)
sphere:
	$(MAKE) -C apps/client.sphere native-run

# Build 3D web client (sphere, WASM)
sphere-web:
	$(MAKE) -C apps/client.sphere web

# DB migrations
migrate-up:
	cd apps/server.cube && goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	cd apps/server.cube && goose -dir migrations postgres "$(DATABASE_URL)" down
