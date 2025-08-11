# Claude Code LLM Gateway Proxy

A Go HTTP proxy server that intercepts Claude Code requests to provide comprehensive logging and automatic prompt filtering with configurable coding style preferences. The proxy acts as a transparent middleware between Claude Code and Anthropic's API.

## Features

### 1. Complete Request/Response Logging
- All Claude Code interactions logged to disk as structured JSON
- Captures original requests, augmented requests, responses, and stream chunks
- Includes error tracking and debugging information
- Log format includes timestamps, request types, and full context

### 2. Automatic Prompt Filtering
- Injects configurable coding style instructions into every user message
- Currently in alpha - configuration system not yet implemented
- Designed to support file-type-specific coding style preferences

### 3. OAuth Credential Integration
- Automatically detects and uses existing Claude Code OAuth credentials
- Supports both OAuth tokens and API keys as fallback
- No need for separate API key setup if Claude Code is already authenticated

### 4. Dual API Format Support
- **Anthropic Native Format**: `POST /v1/messages` (used by Claude Code)
- **OpenAI Compatible Format**: `POST /v1/chat/completions` (used by other tools)
- Universal compatibility with both API formats

### 5. Streaming Support
- Full real-time streaming response handling
- Proper Server-Sent Events (SSE) implementation
- Individual stream chunks logged for debugging

## Quick Start

1. **Build the proxy**:
   ```bash
   make build
   ```

2. **Run with OAuth (recommended)**:
   ```bash
   export ANTHROPIC_BASE_URL=http://localhost:8080
   ./bin/claude-proxy
   ```

3. **Or run with API key**:
   ```bash
   cp .env.example .env
   # Edit .env with your actual ANTHROPIC_API_KEY
   make run-env
   ```

4. **Configure Claude Code to use the proxy**:
   ```bash
   export ANTHROPIC_BASE_URL=http://localhost:8080
   claude
   ```

## Manual Setup

### Environment Variables

```bash
# Required
export ANTHROPIC_API_KEY=sk-ant-api03-your-key-here

# Optional (with defaults)
export LISTEN_ADDR=:8080                           # Default: :8080
export TARGET_URL=https://api.anthropic.com        # Default: https://api.anthropic.com
export LOG_FILE=claude-proxy.log                   # Default: claude-proxy.log
```

### Build and Run

```bash
# Build
go build -o bin/claude-proxy main.go

# Run
./bin/claude-proxy
```

## Testing

Test the proxy endpoints:
```bash
chmod +x test-proxy.sh
./test-proxy.sh
```

## How It Works

### Request Flow
1. Claude Code sends request to proxy instead of Anthropic API
2. Proxy logs original request
3. Proxy adds Clear Path coding style instructions to user messages
4. Proxy logs augmented request
5. Proxy forwards request to Anthropic API
6. Proxy logs response/stream chunks
7. Proxy returns response to Claude Code

### Coding Style Instructions

The proxy is designed to automatically append configurable coding style instructions to user messages. The configuration system is not yet implemented in this alpha version.

### Log Format

Each log entry in `claude-proxy.log`:

```json
{
  "timestamp": "2025-08-10T03:10:00Z",
  "type": "original_request|augmented_request|response|stream_chunk|error",
  "request": { /* request object */ },
  "response": { /* response object */ },
  "error": "error message if applicable"
}
```

## Supported Endpoints

- `POST /v1/messages` - Anthropic native format (used by Claude Code)
- `POST /v1/chat/completions` - OpenAI compatible format
- `GET /v1/models` - Model listing
- `GET /health` - Health check

## Configuration Examples

### For different Claude Code models:
```bash
# Use with different models - proxy passes through model names
export ANTHROPIC_BASE_URL=http://localhost:8080
claude --model opus    # or sonnet, haiku
```

### Custom logging location:
```bash
export LOG_FILE=/path/to/custom-log.json
./bin/claude-proxy
```

### Different port:
```bash
export LISTEN_ADDR=:9000
export ANTHROPIC_BASE_URL=http://localhost:9000
```

## Benefits

### For Users
- **Zero Manual Reminders**: Never need to mention coding style preferences again (when implemented)
- **Complete Audit Trail**: Every interaction permanently logged for analysis
- **Zero Configuration**: Works with existing Claude Code OAuth setup
- **Universal Compatibility**: Supports both Claude Code and OpenAI-compatible tools

### For Development
- **Drop-in Replacement**: Single environment variable change
- **Debug Capability**: Stream-level logging helps troubleshoot issues
- **Extensible Architecture**: Easy to add more filters or logging features
- **Production Ready**: Proper error handling, timeouts, resource cleanup  

## Development

The codebase follows consistent Go coding conventions with proper error handling and resource management.

## Troubleshooting

**Proxy won't start**: Check `ANTHROPIC_API_KEY` is set  
**Claude Code not using proxy**: Verify `ANTHROPIC_BASE_URL` is set  
**No logs appearing**: Check file permissions for log file location  
**Connection refused**: Ensure proxy is running and port is correct

## Technical Architecture

### Core Components
- **HTTP Proxy Server**: Standard Go `net/http` implementation
- **Request Augmentation**: Modifies prompts before forwarding to API
- **Dual Format Handlers**: Supports both Anthropic and OpenAI API formats
- **Structured Logging**: JSON-based interaction logging
- **OAuth Integration**: Reads Claude Code credentials from filesystem/keychain

### File Structure
```
├── cmd/llm-proxy/           # Main application entry point
│   ├── main.go             # Application bootstrap
│   └── go.mod              # Module definition for cmd
├── test/                   # Testing utilities
│   ├── test-proxy.sh       # Endpoint testing script
│   └── *.go                # Test files
├── bin/                    # Build output directory
├── *.go                    # Core Go implementation files
├── go.mod                  # Root module definition
├── go.work                 # Go workspace configuration
├── Makefile                # Build and run commands
├── .env.example            # Environment variable template
└── CLAUDE.md               # Claude Code guidance file
```

### Performance & Security
- Uses only standard library (no external dependencies)
- Minimal latency overhead
- OAuth credential reading from secure system storage
- No credential logging (tokens masked in logs)
- Proper authorization header forwarding
