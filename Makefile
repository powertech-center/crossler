# Crossler Build Configuration
# Cross-compilation for all 6 target platforms

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -s -w -X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)

DIST_DIR := dist
GO_BUILD := CGO_ENABLED=0 go build -buildvcs=false -ldflags "$(LDFLAGS)"

.PHONY: all clean test \
	windows-x64 windows-arm64 \
	linux-x64 linux-arm64 \
	macos-x64 macos-arm64

all: linux-x64 linux-arm64 macos-x64 macos-arm64 windows-x64 windows-arm64
	@echo "================================"
	@echo "Build complete! Version: $(VERSION)"
	@ls -lh $(DIST_DIR)/

clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(DIST_DIR)
	@echo "Clean complete!"

test:
	@echo "Running tests..."
	@go test ./...
	@echo "Tests complete!"

$(DIST_DIR):
	@mkdir -p $(DIST_DIR)

# === Linux ===

linux-x64: $(DIST_DIR)
	@echo "Building for Linux x64..."
	@GOOS=linux GOARCH=amd64 $(GO_BUILD) -o $(DIST_DIR)/crossler-linux-x64 ./src

linux-arm64: $(DIST_DIR)
	@echo "Building for Linux arm64..."
	@GOOS=linux GOARCH=arm64 $(GO_BUILD) -o $(DIST_DIR)/crossler-linux-arm64 ./src

# === macOS ===

macos-x64: $(DIST_DIR)
	@echo "Building for macOS x64..."
	@GOOS=darwin GOARCH=amd64 $(GO_BUILD) -o $(DIST_DIR)/crossler-macos-x64 ./src

macos-arm64: $(DIST_DIR)
	@echo "Building for macOS arm64..."
	@GOOS=darwin GOARCH=arm64 $(GO_BUILD) -o $(DIST_DIR)/crossler-macos-arm64 ./src

# === Windows ===

windows-x64: $(DIST_DIR)
	@echo "Building for Windows x64..."
	@GOOS=windows GOARCH=amd64 $(GO_BUILD) -o $(DIST_DIR)/crossler-windows-x64.exe ./src

windows-arm64: $(DIST_DIR)
	@echo "Building for Windows arm64..."
	@GOOS=windows GOARCH=arm64 $(GO_BUILD) -o $(DIST_DIR)/crossler-windows-arm64.exe ./src

help:
	@echo "Crossler Build System"
	@echo "====================="
	@echo ""
	@echo "Available targets:"
	@echo "  all            - Build for all platforms (default)"
	@echo "  clean          - Remove build artifacts"
	@echo "  test           - Run tests"
	@echo "  linux-x64      - Build for Linux x64"
	@echo "  linux-arm64    - Build for Linux arm64"
	@echo "  macos-x64      - Build for macOS x64"
	@echo "  macos-arm64    - Build for macOS arm64"
	@echo "  windows-x64    - Build for Windows x64"
	@echo "  windows-arm64  - Build for Windows arm64"
