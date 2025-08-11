# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build and Development Commands

```bash
# Build the proxy
make build

# Run the proxy with environment file setup
make run-env

# Run the proxy directly (requires ANTHROPIC_API_KEY or Claude Code OAuth)
make run

# Test compilation
make test

# Test OAuth credentials specifically
make test-oauth

# Clean build artifacts
make clean

# Test proxy endpoints (requires proxy to be running)
cd test && ./test-proxy.sh
```

## Architecture Overview

This is a Go HTTP proxy server that sits between Claude Code and Anthropic's API to provide comprehensive logging and automatic prompt filtering with "Clear Path" coding style preferences.

### Core Components

- **Main Proxy Server** (`proxy.go`): HTTP proxy with dual API format support
  - Handles both Anthropic native format (`/v1/messages`) and OpenAI compatible format (`/v1/chat/completions`) 
  - Implements streaming and non-streaming responses
  - Automatic request augmentation with coding style instructions

- **OAuth Integration** (`oauth.go`): Automatically detects existing Claude Code credentials
  - Reads from macOS keychain or filesystem locations
  - No separate API key setup required if Claude Code is authenticated

- **Request Types** (`types.go`): Data structures for both API formats
  - `AnthropicMessageRequest`/`AnthropicMessage` for Claude Code format
  - `ChatCompletionRequest`/`ChatCompletionMessage` for OpenAI format
  - `FlexibleString` type handles both string and object array content

- **Prompt Filtering** (`prompt_filter.go`): Injects Clear Path coding style instructions
  - Applied to all user messages automatically
  - Includes Go-specific patterns like `goto end`, named returns, minimal nesting

- **Structured Logging** (`logger.go`): JSON-based interaction logging
  - Logs original requests, augmented requests, responses, and stream chunks
  - Includes error tracking and debugging information

### Clear Path Coding Style

The proxy automatically injects these coding conventions into every request:
- Minimize nesting wherever possible
- Avoid `else` statements where possible
- Use `goto end` pattern instead of early returns
- Single `end:` label and return per function
- Named return variables (Go-specific)
- No compound expressions in control flow
- Declare all vars before first `goto`

### File Structure

```
├── cmd/llm-proxy/           # Main application entry point
│   ├── main.go             # Application bootstrap
│   └── go.mod              # Module definition for cmd
├── test/                   # Testing utilities
│   ├── test-proxy.sh       # Endpoint testing script
│   └── oauth_test.go       # OAuth testing
├── docs/                   # Documentation
├── proxy.go                # Core proxy implementation (~494 lines)
├── oauth.go                # OAuth credential detection
├── types.go                # Request/response data structures
├── prompt_filter.go        # Clear Path style injection
├── logger.go               # Structured JSON logging
├── config.go               # Configuration management
├── util.go                 # Utility functions
├── go.mod                  # Root module definition
├── go.work                 # Go workspace configuration
└── Makefile                # Build and run commands
```

## Configuration

Environment variables (optional with defaults):
- `ANTHROPIC_API_KEY`: API key (uses Claude Code OAuth if empty)
- `LISTEN_ADDR`: Listen address (default: `:8080`)
- `TARGET_URL`: Anthropic API URL (default: `https://api.anthropic.com`)
- `LOG_FILE`: Log file path (default: `claude-proxy.log`)

## Claude Code Integration

Set the base URL to use the proxy:
```bash
export ANTHROPIC_BASE_URL=http://localhost:8080
claude
```

## Supported Endpoints

- `POST /v1/messages` - Anthropic native format (used by Claude Code)
- `POST /v1/chat/completions` - OpenAI compatible format
- `GET /v1/models` - Model listing
- `GET /health` - Health check

## Testing

The proxy includes comprehensive endpoint testing via `test/test-proxy.sh` which tests health, models, non-streaming, and streaming endpoints.

## Development Notes

- Uses Go standard library only (no external dependencies)
- Follows Clear Path coding style it promotes
- Production-ready with proper timeouts, error handling, and resource cleanup
- Handles both streaming and non-streaming responses with proper SSE implementation