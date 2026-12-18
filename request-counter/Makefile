.PHONY: build build-migrate run migrate

build:
	@go build -o ./out/server ./cmd

build-migrate:
	@go build -o ./out/migrate ./cmd/migrate

run: build
	@./out/server

migrate: build-migrate
	@./out/migrate
