.PHONY: build build-migrate run migrate images

build:
	@go build -o ./out/server ./cmd/server

build-migrate:
	@go build -o ./out/migrate ./cmd/migrate

run: build
	@./out/server

migrate: build-migrate
	@./out/migrate

images:
	docker build --target migrations -t request-counter-migrations:1.0 .
	docker build --target server -t request-counter:1.0 .
