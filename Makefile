.PHONY: build run stop test stress clean

APP_NAME=rate-limiter-api
DOCKER_COMPOSE=docker-compose.yml

buiild:
	@echo "Buildando imagem Docker..."
	docker compose build

run:
	@echo "Subindo containers (API + Prometeus)"
	docker compose up -d

stop:
	@echo "Parando containers..."
	docker compose down

test:
	@go test -v -race ./internal/...

stress:
	@go run cmd/stress/main.go

clean:
	@rm -rf bin/
	docker system prune -f
