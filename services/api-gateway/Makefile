ifneq ($(wildcard .env),)
    include .env
    export $(shell sed 's/=.*//' .env)
endif

run: 
	go run ./cmd/main/main.go

gen:
	go generate ./...
