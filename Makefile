.PHONY: db-up db-down backend-dev backend-test frontend-dev frontend-test frontend-build

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

backend-dev:
	cd backend && go run ./cmd/server

backend-test:
	cd backend && go test ./...

frontend-dev:
	cd frontend && npm run dev

frontend-test:
	cd frontend && npm test

frontend-build:
	cd frontend && npm run build
