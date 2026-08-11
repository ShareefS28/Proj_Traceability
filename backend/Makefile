.PHONY: test test-unit test-integration test-coverage test-verbose build run

# Run unit tests only (fast, no external deps)
test-unit:
	go test ./internal/... -short -count=1

# Run unit tests with verbose output
test-verbose:
	go test ./internal/... -v -count=1

# Run integration tests (requires Docker/PostgreSQL)
test-integration:
	go test -tags=integration ./tests/... -v -count=1

# Run all tests
test:
	go test ./internal/... -count=1

# Generate coverage report
test-coverage:
	go test ./internal/... -coverprofile=coverage.out -count=1
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Build
build:
	go build -o bin/server ./cmd/server

# Run dev server
run:
	go run ./cmd/server

# Clean
clean:
	rm -f bin/server coverage.out coverage.html
