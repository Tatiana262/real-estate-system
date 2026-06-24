# Variables
DB_DRIVER := postgres
DB_STRING := "postgres://postgres:password@localhost:5432/re-kufar-parser?sslmode=disable"
DIR_MIGRATIONS := ./migrations

# Targets
.PHONY: run migrate-up migrate-down

run:
	air

migrate-up:
	goose -dir $(DIR_MIGRATIONS) $(DB_DRIVER) $(DB_STRING) up

migrate-down:
	goose -dir $(DIR_MIGRATIONS) $(DB_DRIVER) $(DB_STRING) down
