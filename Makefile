.PHONY: all build-amd64 build-arm64 link clean test

# Default target: build both architectures
all: build-amd64 build-arm64

# Build for Linux amd64 (x86_64)
build-amd64:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o healthcheck-amd64 main.go

# Build for Linux arm64 (aarch64)
build-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o healthcheck-arm64 main.go

# Create symlink for current architecture
link:
	@ln -sf healthcheck-$$(uname -m | sed 's/x86_64/amd64/' | sed 's/aarch64/arm64/') healthcheck

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -f healthcheck healthcheck-amd64 healthcheck-arm64

# Build for current OS/architecture (for local testing)
build-local:
	go build -ldflags="-s -w" -o healthcheck main.go
