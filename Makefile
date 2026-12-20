.PHONY: dev dev-db server circle sphere migrate-up migrate-down

# Start full stack (postgres + server + circle)
dev:
	docker compose up

# Start only postgres (useful for local server dev)
dev-db:
	docker compose up postgres

# Run Go server locally with hot-reload
server:
	cd apps/server && air

# Run 2D client (circle) locally
circle:
	cd apps/circle && pnpm dev

# Build and run 3D client (sphere)
sphere:
	$(MAKE) -C apps/sphere run

# DB migrations
migrate-up:
	cd apps/server && goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	cd apps/server && goose -dir migrations postgres "$(DATABASE_URL)" down
