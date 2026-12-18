DATABASE_URL ?= postgres://social:social@localhost:5432/gopher-social?sslmode=disable&connect_timeout=5
PORT ?= 8080
export DATABASE_URL
export PORT

.PHONY: up down build run test migrate-create

up:
	docker compose up -d --wait

down:
	docker compose down

migrate-create:
	mkdir -p migrations
	goose -dir migrations create $(name) sql

migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-status:
	go run ./cmd/migrate status

build:
	mkdir -p bin
	go build -o bin/api ./cmd/server

run: build
	./bin/api

test:
	go test -race ./...
