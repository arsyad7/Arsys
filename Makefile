.PHONY: help build run test docker-up docker-down docker-logs docker-rebuild models-pull test-api clean loki-status

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Build the Go binary
	go build -o bin/api ./cmd/api

run: ## Run the application locally
	go run ./cmd/api

test: ## Run tests
	go test -v ./...

docker-up: ## Start all services with docker-compose
	docker-compose up -d

docker-down: ## Stop all services
	docker-compose down

docker-logs: ## Follow docker logs
	docker-compose logs -f

docker-rebuild: ## Rebuild and restart API service
	docker-compose up -d --build api

models-pull: ## Pull Ollama models
	docker exec -it arsys-ollama ollama pull nomic-embed-text
	docker exec -it arsys-ollama ollama pull llama3.2

loki-status: ## Check Loki readiness
	curl -s http://localhost:3100/ready

test-api: ## Test API endpoints
	bash scripts/test_api.sh

clean: ## Clean build artifacts
	rm -rf bin/
	go clean
