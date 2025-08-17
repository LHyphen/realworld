.PHONY: build run

# Build the application
build:
	@echo "Building..."
	@go build -o ./bin/ ./...

# Run the application
run: build
	@bin/server.exe -f bin/config.yaml
