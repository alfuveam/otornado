# Variáveis do shell têm prioridade: com o .env.prod carregado
# (source ../.env.prod) o .env de dev não é lido.
ifndef DATABASE_HOST
ifneq (,$(wildcard ./.env))
    include .env
    export
endif
endif

build:
	@go build -o bin/backend main.go

test:
	@go test -v ./...

run: build
	@./bin/backend

db-version:
	@goose --version

db-create:
	@if [ -z "$(word 2, $(MAKECMDGOALS))" ]; then \
		echo "Error: migration name is required. Use 'make db-create name_of_migration'"; \
		exit 1; \
	fi
	@goose -dir db/migrations create $(word 2, $(MAKECMDGOALS)) sql

# PostgreSQL Goose format: "postgres://user:pass@host:port/dbname?sslmode=disable"
db-up:
	@goose -dir db/migrations postgres "postgres://$(DATABASE_USER):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=disable" up

db-down:
	@goose -dir db/migrations postgres "postgres://$(DATABASE_USER):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=disable" down

db-redo:
	@goose -dir db/migrations postgres "postgres://$(DATABASE_USER):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=disable" redo

db-status:
	@goose -dir db/migrations postgres "postgres://$(DATABASE_USER):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=disable" status

# Dummy catch-all rule to allow extra arguments for db-create
%:
	@:
