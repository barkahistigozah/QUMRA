SHELL := /bin/sh

.PHONY: dev up down frontend backend test migrate-up migrate-down sqlc

dev: up

up:
	docker compose up --build

down:
	docker compose down

frontend:
	cd frontend && bun run dev

backend:
	cd backend && go run ./cmd/api

test:
	cd backend && go test ./...
	cd frontend && bun run build

migrate-up:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir db/migrations postgres "$$DATABASE_URL" up

migrate-down:
	go run github.com/pressly/goose/v3/cmd/goose@latest -dir db/migrations postgres "$$DATABASE_URL" down

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate
