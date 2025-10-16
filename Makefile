# The name of the resulting binary
BINARY_NAME := ccwc

# The location of the main package source file(s)
# Assuming main function is in ./cmd/wc.go
CMD_PATH := ./cmd/wc.go

# The directory where the final binary will be placed
OUTPUT_DIR := bin

# The file used to store test coverage data
COVERAGE_FILE := coverage.out
COVERAGE_HTML_FILE := coverage.html

# Default target: builds the binary.
all: build

# Builds the main executable.
build:
	@echo "Building $(BINARY_NAME)..."
	go build -o $(OUTPUT_DIR)/$(BINARY_NAME) $(CMD_PATH)
	@echo "Build complete. Binary available at $(OUTPUT_DIR)/$(BINARY_NAME)"

# Runs all unit tests.
test:
	@echo "Running all unit tests..."
	go test -v ./...

# Runs tests and generates a detailed coverage report file.
test-coverage:
	@echo "Generating test coverage profile..."
	go test -v ./... -coverprofile=$(COVERAGE_FILE)

# Views the generated coverage report in a browser. Requires running 'test-coverage' first.
test-coverage-view:
	@echo "Opening coverage report in browser..."
	go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML_FILE)
	@echo "Report saved to $(COVERAGE_HTML_FILE). Please open this file in your browser to view the coverage."

# Generates and displays package documentation (uses godoc server).
# Access documentation at http://localhost:6060 after running.
doc:
	@echo "Starting Go documentation server on port 6060..."
	@echo "Open your browser to http://localhost:6060 and navigate to the project directory."
	godoc -http=:6060

# Cleans up generated files (binary and coverage file).
clean:
	@echo "Cleaning up generated files..."
	rm -f $(OUTPUT_DIR)/$(BINARY_NAME) $(COVERAGE_FILE) $(COVERAGE_HTML_FILE)
	rm -rf $(OUTPUT_DIR)
	@echo "Clean complete."

install:
	go install golang.org/x/tools/cmd/godoc@latest
	

.PHONY: all build test test-coverage test-coverage-view doc clean install
