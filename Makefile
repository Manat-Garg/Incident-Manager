APP_NAME=im-core

# Run the Go app
run:
	go run sprinklr-im/cmd/server/main.go

run-worker:
	go run sprinklr-im/cmd/worker/main.go

# Build binary
build:
	go build -o $(APP_NAME) cmd/server/main.go

# Run tests
test:
	go test ./...

# Format code
fmt:
	go fmt ./...

# Tidy dependencies
tidy:
	go mod tidy

# Start Postgres (Docker)
db-up:
	docker-compose up -d

# Stop Postgres
db-down:
	docker-compose down

# View logs (DB)
db-logs:
	docker-compose logs -f postgres

# Restart DB
db-restart:
	docker-compose down && docker-compose up -d

# Clean build
clean:
	rm -f $(APP_NAME)