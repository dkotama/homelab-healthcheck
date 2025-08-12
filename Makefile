.PHONY: build run stop clean test

# Variables
CONTAINER_NAME = healthcheck-server
IMAGE_NAME = healthcheck-app
TOKEN = slkdjlaksjldkjsalkdjsa

# Build the Docker image
build:
	docker-compose build

# Run the application
run:
	docker-compose up -d

# Stop the application
stop:
	docker-compose down

# Restart the application
restart: stop run

# View logs
logs:
	docker-compose logs -f

# Clean up everything
clean:
	docker-compose down -v --rmi all
	docker system prune -f

# Test the health endpoint
test:
	@echo "Testing health endpoint..."
	curl -s "http://localhost:8080/?token=$(TOKEN)" | jq .
	@echo "\n\nTesting ping endpoint..."
	curl -s "http://localhost:8080/ping" | jq .

# Test without jq
test-simple:
	@echo "Testing health endpoint..."
	curl -s "http://localhost:8080/?token=$(TOKEN)"
	@echo "\n\nTesting ping endpoint..."
	curl -s "http://localhost:8080/ping"

# Build and run in one command
up: build run

# Check container status
status:
	docker-compose ps

# Execute shell in container
shell:
	docker-compose exec healthcheck /bin/sh

# Build locally (without Docker)
build-local:
	go mod tidy
	go build -o healthcheck main.go

# Run locally (without Docker)
run-local:
	HEALTH_TOKEN=$(TOKEN) PORT=8080 ./healthcheck

# Install dependencies
deps:
	go mod download
	go mod verify