# Load DATABASE_URL and ADDR from .env (if it exists) and pass them to commands.
-include .env
export

.PHONY: setup db-up db-down migrate dev backend frontend test test-backend test-frontend lint fmt

## setup: install dependencies and create .env
setup:
	test -f .env || cp .env.example .env
	cd backend && go mod download
	cd frontend && npm ci

## db-up: start Postgres in Docker and wait until it's ready
db-up:
	docker compose up -d --wait db

## db-down: stop Postgres (keeps the data)
db-down:
	docker compose down

## migrate: apply pending database migrations
migrate:
	cd backend && go run ./cmd/migrate

## dev: run the backend (:8080) and frontend (:5173) together
dev:
	$(MAKE) -j2 backend frontend

backend:
	cd backend && go run ./cmd/server

frontend:
	cd frontend && npm run dev

## test: run all tests
test: test-backend test-frontend

test-backend:
	cd backend && go test ./...

test-frontend:
	cd frontend && npm test

## lint: go vet + gofmt check, ESLint + Prettier check
lint:
	cd backend && go vet ./... && test -z "$$(gofmt -l .)"
	cd frontend && npm run lint

## fmt: format all code
fmt:
	cd backend && gofmt -w .
	cd frontend && npm run format
