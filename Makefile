# fento-be Makefile
# Usage: make <target>   (e.g. make dev)
# .PHONY = these targets are not file names, always run them.
.PHONY: dev run build test tidy clean help

# Default target when running "make" with no arguments.
help:
	@echo "Available commands:"
	@echo "  make dev    - run with hot-reload (air)"
	@echo "  make run    - run once (go run)"
	@echo "  make build  - build binary to ./bin/server.exe"
	@echo "  make test   - run all tests"
	@echo "  make tidy   - tidy dependencies (go mod tidy)"
	@echo "  make clean  - remove build artifacts"

# Hot-reload (like npm run dev). Requires air installed.
dev:
	air ./cmd/server

# Run once without hot-reload.
run:
	go run ./cmd/server

# Build production binary.
build:
	go build -o ./bin/server.exe ./cmd/server

# Run unit tests.
test:
	go test ./...

# Tidy dependencies.
tidy:
	go mod tidy

# Remove build artifacts.
clean:
	@if exist tmp rmdir /s /q tmp
	@if exist bin rmdir /s /q bin
