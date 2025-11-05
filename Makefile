.PHONY: build clean install uninstall run test

# Binary name
BINARY=sgdu

# Build directory
BUILD_DIR=.

# Installation directory
INSTALL_DIR=/usr/local/bin

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Build the project
build:
	@echo "Building $(BINARY)..."
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY) ./cmd/sgdu
	@echo "Build complete: $(BUILD_DIR)/$(BINARY)"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -f $(BUILD_DIR)/$(BINARY)
	@echo "Clean complete"

# Install to system
install: build
	@echo "Installing $(BINARY) to $(INSTALL_DIR)..."
	sudo cp $(BUILD_DIR)/$(BINARY) $(INSTALL_DIR)/
	sudo chmod +x $(INSTALL_DIR)/$(BINARY)
	@echo "Installation complete. Run '$(BINARY)' from anywhere."

# Uninstall from system
uninstall:
	@echo "Uninstalling $(BINARY) from $(INSTALL_DIR)..."
	sudo rm -f $(INSTALL_DIR)/$(BINARY)
	@echo "Uninstall complete"

# Run the application
run: build
	./$(BUILD_DIR)/$(BINARY)

# Run with flags
run-sorted: build
	./$(BUILD_DIR)/$(BINARY) -usage

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy
	@echo "Dependencies updated"

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Display help
help:
	@echo "Makefile for $(BINARY)"
	@echo ""
	@echo "Available targets:"
	@echo "  build        - Build the binary"
	@echo "  clean        - Remove build artifacts"
	@echo "  install      - Install to $(INSTALL_DIR) (requires sudo)"
	@echo "  uninstall    - Remove from $(INSTALL_DIR) (requires sudo)"
	@echo "  run          - Build and run the application"
	@echo "  run-sorted   - Build and run with usage sorting"
	@echo "  deps         - Download and tidy dependencies"
	@echo "  test         - Run tests"
	@echo "  help         - Display this help message"
