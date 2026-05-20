ifneq ($(wildcard .env),)
    include .env
    export $(shell sed 's/=.*//' .env)
endif

run: 
	go run ./cmd/main/

seed:
	go run ./cmd/seed/

sql: 
	sqlc generate

gen:
	go generate ./...

# Migration commands - Install: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
up:
	migrate -path migrations -database "postgres://$(DATABASE_USER):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=disable" up

down:
	migrate -path migrations -database "postgres://$(DATABASE_USER):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=disable" down 1

drop:
	migrate -path migrations -database "postgres://$(DATABASE_USER):$(DATABASE_PASSWORD)@$(DATABASE_HOST):$(DATABASE_PORT)/$(DATABASE_NAME)?sslmode=disable" drop

create:
ifndef name
	$(error "Please provide a name for the migration. Usage: make create name=<migration_name>")
endif
	migrate create -ext sql -dir migrations -seq $(name)
