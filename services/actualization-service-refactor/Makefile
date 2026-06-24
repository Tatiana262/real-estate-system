# Variables
DB_DRIVER := postgres
DB_STRING := "postgres://user:password@localhost:5433/re-actualization-service?sslmode=disable"
DIR_MIGRATIONS := ./migrations

# Targets
.PHONY: run migrate-up migrate-down

run:
	air

migrate-up:
	goose -dir $(DIR_MIGRATIONS) $(DB_DRIVER) $(DB_STRING) up

migrate-down:
	goose -dir $(DIR_MIGRATIONS) $(DB_DRIVER) $(DB_STRING) down
