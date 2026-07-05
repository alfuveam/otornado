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
	@goose mysql -dir db/migrations create $(word 2, $(MAKECMDGOALS)) sql

# MySQL Goose format: "user:pass@tcp(host:port)/dbname"
db-up:
	@goose -dir db/migrations mysql "$(DATABASE_USER):$(DATABASE_PASSWORD)@tcp($(DATABASE_HOST):$(DATABASE_PORT))/$(DATABASE_NAME)?parseTime=true" up

db-down:
	@goose -dir db/migrations mysql "$(DATABASE_USER):$(DATABASE_PASSWORD)@tcp($(DATABASE_HOST):$(DATABASE_PORT))/$(DATABASE_NAME)?parseTime=true" down

db-redo:
	@goose -dir db/migrations mysql "$(DATABASE_USER):$(DATABASE_PASSWORD)@tcp($(DATABASE_HOST):$(DATABASE_PORT))/$(DATABASE_NAME)?parseTime=true" redo

db-status:
	@goose -dir db/migrations mysql "$(DATABASE_USER):$(DATABASE_PASSWORD)@tcp($(DATABASE_HOST):$(DATABASE_PORT))/$(DATABASE_NAME)?parseTime=true" status

# Dummy catch-all rule to allow extra arguments for db-create
%:
	@:
