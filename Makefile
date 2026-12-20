# Подхватываем .env, если он есть, и передаём переменные в команды.
-include .env
export

.PHONY: run start build test lint docker-up docker-down autostart-on autostart-off

run: build
	./bin/tracker

# без сборки, так сервис запускает launchd
start:
	@./bin/tracker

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

# только для Mac; после правок в коде или .env запусти autostart-on ещё раз
autostart-on: build
	./scripts/autostart.sh on

autostart-off:
	./scripts/autostart.sh off
