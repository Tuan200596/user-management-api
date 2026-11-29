
ENV_FILE ?= .env
PERF_ENV_FILE ?= .env.perf

DEV_COMPOSE = docker-compose.dev.yml
PROD_COMPOSE = docker-compose.prod.yml
NOAPP_COMPOSE = docker-compose.noapp.yml
PERF_COMPOSE = docker-compose.perf.yml

DEV = docker compose -f $(DEV_COMPOSE) --env-file $(ENV_FILE)
PROD = docker compose -f $(PROD_COMPOSE) --env-file $(ENV_FILE)
NOAPP = docker compose -f $(NOAPP_COMPOSE) --env-file $(ENV_FILE)
PERF = docker compose -f $(PERF_COMPOSE) --env-file $(PERF_ENV_FILE)

.PHONY: help build server worker test vet check sqlc \
	dev stop-dev logs-dev \
	prod stop-prod logs-prod \
	noapp stop-noapp \
	perf stop-perf logs-perf \
	migrate-up bash

help:
	@echo "Available commands:"
	@echo "  make build       Build API and worker"
	@echo "  make check       Build, test and vet"
	@echo "  make sqlc        Generate database code"
	@echo "  make dev         Start development services"
	@echo "  make prod        Start production services"
	@echo "  make noapp       Start infrastructure only"
	@echo "  make perf        Start performance environment"
	@echo "  make migrate-up  Apply pending migrations"

build:
	go build -trimpath -o bin/api.exe ./cmd/api
	go build -trimpath -o bin/worker.exe ./cmd/worker

server:
	go run ./cmd/api

worker:
	go run ./cmd/worker

test:
	go test ./...

vet:
	go vet ./...

check:
	go build ./...
	go test ./...
	go vet ./...

sqlc:
	sqlc generate -f sqlc.yml

dev:
	$(DEV) up -d --build

stop-dev:
	$(DEV) down

logs-dev:
	$(DEV) logs -f --tail=100

prod:
	$(PROD) up -d --build

stop-prod:
	$(PROD) down

logs-prod:
	$(PROD) logs -f --tail=100

noapp:
	$(NOAPP) up -d

stop-noapp:
	$(NOAPP) down

perf:
	$(PERF) up -d --build

stop-perf:
	$(PERF) down

logs-perf:
	$(PERF) logs -f --tail=100

migrate-up:
	$(DEV) run --rm migrate

bash:
	$(DEV) exec api sh
