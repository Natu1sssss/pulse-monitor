.PHONY: build run test lint clean docker-up docker-down migrate

BINARY_NAME=pulse
GO=go

build:
	$(GO) build -o $(BINARY_NAME) ./cmd/server

run: build
	./$(BINARY_NAME)

test:
	$(GO) test -v -race -cover ./...

lint:
	golangci-lint run ./...

clean:
	rm -f $(BINARY_NAME)
	rm -rf dist/

docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down -v

docker-logs:
	docker-compose logs -f

dev:
	DATABASE_URL="postgres://pulse:pulse@localhost:5432/pulse?sslmode=disable" $(GO) run ./cmd/server

.DEFAULT_GOAL := build
