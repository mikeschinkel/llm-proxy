.PHONY: build run clean test test-oauth debug-auth test-integration test-integration-mock

# Build the proxy
build:
	cd cmd/llm-proxy && go build -o ../../bin/claude-proxy .

# Run the proxy (uses OAuth if no ANTHROPIC_API_KEY set)
run: build
	./bin/claude-proxy

# Run with environment file
run-env: build
	@if [ ! -f .env ]; then \
		echo "Creating .env from .env.example..."; \
		cp .env.example .env; \
		echo "Edit .env if you want to use API key instead of OAuth"; \
	fi
	export $$(grep -v '^#' .env | xargs) && ./bin/claude-proxy

# Clean build artifacts
clean:
	rm -rf bin/

# Test the proxy (basic compile check)
test:
	cd cmd/llm-proxy && go build -o /dev/null .
	@echo "Build test passed"

# Test OAuth credentials
test-oauth:
	go run test-oauth.go oauth.go
	@echo "OAuth test complete"

# Debug authentication issues
debug-auth:
	cd cmd/debug-auth && go run .
	@echo "Authentication debug complete"

# Run integration tests against real Anthropic API
test-integration:
	cd test && go test -v .
	@echo "Integration tests complete"

# Run integration tests with mock API
test-integration-mock:
	cd test && USE_MOCK_API=true go test -v .
	@echo "Mock integration tests complete"

# Create bin directory
bin:
	mkdir -p bin
