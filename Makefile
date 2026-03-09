.PHONY: run build docker-up docker-down migrate swag-init

run:
	go run cmd/main.go

build:
	go build -o bin/app cmd/main.go

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

# Assume migration happens at startup, but for manual use we can add tools if needed
migrate:
	go run cmd/migrate/main.go || echo "Migration command placeholder"

swag-init:
	swag init -d ./internal/handlers,.,./internal/models -g ../cmd/main.go -o ./docs/swagger
