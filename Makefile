.PHONY: build install clean release test

BINARY_NAME=ganttdown
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_FLAGS=-ldflags "-X main.version=$(VERSION)"

# Build for current platform
build:
	go build $(BUILD_FLAGS) -o $(BINARY_NAME) ./cmd/ganttdown

# Install to /usr/local/bin
install: build
	cp $(BINARY_NAME) /usr/local/bin/$(BINARY_NAME)
	@echo "Installed to /usr/local/bin/$(BINARY_NAME)"

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -rf dist/

# Run tests
test:
	go test ./...

# Build releases for all platforms
release: clean
	mkdir -p dist
	GOOS=darwin GOARCH=arm64 go build $(BUILD_FLAGS) -o dist/$(BINARY_NAME)-darwin-arm64 ./cmd/ganttdown
	GOOS=darwin GOARCH=amd64 go build $(BUILD_FLAGS) -o dist/$(BINARY_NAME)-darwin-amd64 ./cmd/ganttdown
	GOOS=linux GOARCH=amd64 go build $(BUILD_FLAGS) -o dist/$(BINARY_NAME)-linux-amd64 ./cmd/ganttdown
	GOOS=linux GOARCH=arm64 go build $(BUILD_FLAGS) -o dist/$(BINARY_NAME)-linux-arm64 ./cmd/ganttdown
	GOOS=windows GOARCH=amd64 go build $(BUILD_FLAGS) -o dist/$(BINARY_NAME)-windows-amd64.exe ./cmd/ganttdown
	@echo "Built releases in dist/"
	@ls -la dist/

# Quick demo
demo: build
	./$(BINARY_NAME) -v examples/website-launch.md -o examples/website-launch.svg
	@echo "\nGenerated examples/website-launch.svg"
