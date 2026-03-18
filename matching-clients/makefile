# Directories
BUILD_DIR = out/build

# Find all Go files in src/apps/
APP_SOURCES := $(wildcard src/apps/*.go)
# Generate binary names from source files (remove .go extension and path)
APP_BINARIES := $(patsubst src/apps/%.go,$(BUILD_DIR)/%,$(APP_SOURCES))

# Build all applications
.PHONY: all
all: $(APP_BINARIES)

# Pattern rule to build each app
$(BUILD_DIR)/%: src/apps/%.go
	@mkdir -p "$(BUILD_DIR)"
	go build -o $@ $<
	@echo "✅ Built $@"

# Individual app targets for backwards compatibility
.PHONY: matching-engine-tester
matching-engine-tester:
	mkdir -p "$(BUILD_DIR)"
	go build -o "$(BUILD_DIR)/MatchingEngineTester" ./cmd/matching-engine-tester

# Clean build artifacts
.PHONY: clean
clean:
	rm -rf "$(BUILD_DIR)"
	@echo "✅ Cleaned build directory"
