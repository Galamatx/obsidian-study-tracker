# Подхватываем .env, если он есть, и передаём переменные в команды.
-include .env
export

.PHONY: run build test lint docker-up docker-down

run: build
	./bin/tracker

build:
	go build -o bin/tracker ./cmd/tracker

test:
	go test -race ./...

lint:
	golangci-lint run

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down
