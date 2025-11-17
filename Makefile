.PHONY: help dev build build-cli build-gui clean install-deps

help:
	@echo "Premium Trading Client - Build Commands"
	@echo ""
	@echo "Available commands:"
	@echo "  make dev          - Run GUI in development mode"
	@echo "  make build-cli    - Build CLI version"
	@echo "  make build-gui    - Build GUI for current platform"
	@echo "  make build-all    - Build GUI for all platforms"
	@echo "  make install-deps - Install all dependencies"
	@echo "  make clean        - Clean build artifacts"

dev:
	@echo "Starting GUI in development mode..."
	cd frontend && npm install
	wails dev -appargs "-config dev"

build-cli:
	@echo "Building CLI version..."
	go build -o bin/premium-client ./cmd/client/

build-gui:
	@echo "Building GUI for current platform..."
	cd frontend && npm install && npm run build
	wails build -clean

build-windows:
	@echo "Building GUI for Windows..."
	cd frontend && npm install && npm run build
	wails build -platform windows/amd64 -clean

build-macos:
	@echo "Building GUI for macOS..."
	cd frontend && npm install && npm run build
	wails build -platform darwin/universal -clean

build-linux:
	@echo "Building GUI for Linux..."
	cd frontend && npm install && npm run build
	wails build -platform linux/amd64 -clean

build-all: build-windows build-macos build-linux
	@echo "All platforms built successfully!"

install-deps:
	@echo "Installing Go dependencies..."
	go mod download
	@echo "Installing Wails CLI..."
	go install github.com/wailsapp/wails/v2/cmd/wails@latest
	@echo "Installing frontend dependencies..."
	cd frontend && npm install

clean:
	@echo "Cleaning build artifacts..."
	rm -rf build/
	rm -rf bin/
	rm -rf frontend/dist/
	rm -rf frontend/node_modules/

test:
	@echo "Running tests..."
	go test -v ./...

.DEFAULT_GOAL := help
