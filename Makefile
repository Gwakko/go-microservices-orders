.PHONY: proto build test test-verbose test-coverage lint clean docker-up docker-down migrate-up

proto:
	@echo "Generating proto..."
	@PATH="$$PATH:$$(go env GOPATH)/bin" protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/common/v1/*.proto \
		proto/keygen/v1/*.proto \
		proto/order/v1/*.proto \
		proto/payment/v1/*.proto

build:
	@echo "Building services..."
	@go build -o bin/gateway ./cmd/gateway
	@go build -o bin/order ./cmd/order
	@go build -o bin/payment ./cmd/payment
	@go build -o bin/notification ./cmd/notification
	@go build -o bin/keygen ./cmd/keygen
	@echo "Done"

test:
	go test ./...

test-verbose:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/ coverage.out coverage.html

docker-up:
	docker compose up -d

docker-down:
	docker compose down

docker-build:
	docker compose build

migrate-up:
	@for dir in migrations/*/; do \
		service=$$(basename $$dir); \
		echo "Migrating $$service..."; \
		for f in $$dir*.sql; do \
			psql "$$DATABASE_URL" -f "$$f"; \
		done \
	done
