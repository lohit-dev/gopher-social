DATABASE_URL ?= postgres://social:social@localhost:5432/gopher-social?sslmode=disable&connect_timeout=5
export DATABASE_URL

.PHONY: up down build run test migrate

up:
	docker compose up -d --wait

down:
	docker compose down

migrate-create:
	mkdir -p migrations
	goose -dir migrations create $(name) sql

build:
	mkdir -p bin
	go build -o bin/api ./cmd/api

run: build
	./bin/api

test:
	go test -race ./...
