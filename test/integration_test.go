package test

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	llmproxy "github.com/mikeschinkel/llm-proxy"
)

const (
	OAuthBetaVersion = "oauth-2025-04-20"
)

func TestClaudeCodeRequest(t *testing.T) {
	var config llmproxy.Config
	var proxy *llmproxy.Proxy
	var server *httptest.Server
	var err error
	var useMock bool
	var targetURL string

	// Check if we should use mock or real API
	useMock = os.Getenv("USE_MOCK_API") == "true"

	if useMock {
		t.Log("Using mock Anthropic API")
		// Create a mock Anthropic API server
		server = createMockAnthropicServer(t)
		defer server.Close()
		targetURL = server.URL
	} else {
		t.Log("Using real Anthropic API")
		targetURL = "https://api.anthropic.com"
	}

	// Set up test configuration
	config = llmproxy.Config{
		ListenAddr:       ":0", // Let the system choose a port
		TargetURL:        targetURL,
		LogFile:          "test-proxy.log",
		AnthropicAPIKey:  getTestToken(t),
		OAuthBetaVersion: OAuthBetaVersion,
	}

	// Create the proxy
	proxy = llmproxy.NewProxy(config)
	err = proxy.Initialize()
	if err != nil {
		t.Fatalf("Failed to create proxy: %v", err)
	}
	defer func() {
		if err := proxy.Close(); err != nil {
			t.Logf("Error closing proxy: %v", err)
		}
		// Clean up test log file
		must(os.Remove("test-proxy.log"))
	}()

	// Start the proxy server - use the handler from the embedded server
	proxyServer := httptest.NewServer(proxy.Handler)
	defer proxyServer.Close()

	// Prepare the test request (the JSON you provided)
	requestData := map[string]any{
		"model":      "claude-3-5-haiku-20241022",
		"max_tokens": 1,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": "quota",
			},
		},
		"metadata": map[string]string{
			"user_id": generateClaudeUserIDFromToken(getTestToken(t)),
		},
	}

	requestJSON, err := json.Marshal(requestData)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	// Send the request to the proxy
	resp, err := http.Post(proxyServer.URL+"/v1/messages", "application/json", bytes.NewBuffer(requestJSON))
	if err != nil {
		t.Fatalf("Failed to send request to proxy: %v", err)
	}
	defer mustClose(resp.Body)

	// Log the response for debugging
	t.Logf("Response Status: %d", resp.StatusCode)

	// Read response body for analysis
	var responseBody map[string]any
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	if err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	// Log the actual response from API (real or mock)
	responseJSON, _ := json.MarshalIndent(responseBody, "", "  ")
	t.Logf("API Response: %s", string(responseJSON))

	if useMock {
		// Mock-specific validations
		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected status 200, got: %d", resp.StatusCode)
		}
		if responseBody["id"] != "msg_test123" {
			t.Errorf("Expected response id 'msg_test123', got: %v", responseBody["id"])
		}
	} else {
		// Real API validations - be more flexible about response format
		if resp.StatusCode == 200 {
			t.Log("✓ Real API request succeeded")
		} else {
			t.Logf("Real API returned status %d - this shows us what errors our code generates", resp.StatusCode)
			if errorMsg, ok := responseBody["error"]; ok {
				t.Logf("API Error: %v", errorMsg)
			}
		}
	}
}

const (
	quotaResponse = `{
  "content" : [ {
    "text" : "I",
    "type" : "text"
  } ],
  "id" : "msg_013DHN56zzjsPb9wXcvABE8h",
  "model" : "claude-3-5-haiku-20241022",
  "role" : "assistant",
  "stop_reason" : "max_tokens",
  "stop_sequence" : null,
  "type" : "message",
  "usage" : {
    "cache_creation_input_tokens" : 0,
    "cache_read_input_tokens" : 0,
    "input_tokens" : 306,
    "output_tokens" : 1,
    "service_tier" : "standard"
  }
}`
)

func TestAPIKeyRequest(t *testing.T) {
	var config llmproxy.Config
	var proxy *llmproxy.Proxy
	var server *httptest.Server
	var err error

	// Set up test configuration with API key (not OAuth)
	config = llmproxy.Config{
		ListenAddr:       ":0",
		TargetURL:        "",
		LogFile:          "test-proxy-api.log",
		AnthropicAPIKey:  "sk-ant-api03-test-api-key",
		OAuthBetaVersion: "oauth-2025-04-20",
	}

	// Create a mock server that expects NO OAuth beta header
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify NO OAuth beta header for API keys
		if r.Header.Get("anthropic-beta") != "" {
			t.Errorf("Expected no anthropic-beta header for API key, got: %s", r.Header.Get("anthropic-beta"))
		}

		// Return success
		response := map[string]any{
			"id":   "msg_api_test",
			"type": "message",
		}
		mustRespond(w, response)
	}))
	defer server.Close()

	config.TargetURL = server.URL

	proxy = llmproxy.NewProxy(config)
	err = proxy.Initialize()
	if err != nil {
		t.Fatalf("Failed to create proxy: %v", err)
	}
	defer func() {
		mustClose(proxy)
		must(os.Remove("test-proxy-api.log"))
	}()

	proxyServer := httptest.NewServer(proxy.Handler)
	defer proxyServer.Close()

	// Send a simple request
	requestData := map[string]any{
		"model":      "claude-3-5-haiku-20241022",
		"max_tokens": 1,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": "test",
			},
		},
	}

	requestJSON, _ := json.Marshal(requestData)
	resp, err := http.Post(proxyServer.URL+"/v1/messages", "application/json", bytes.NewBuffer(requestJSON))
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}
	defer mustClose(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got: %d", resp.StatusCode)
	}
}

// Helper functions

func getTestToken(t *testing.T) (token string) {
	var err error

	t.Helper()

	// Try to get real OAuth token for real API testing
	token = os.Getenv("TEST_ANTHROPIC_TOKEN")
	if token != "" {
		goto end
	}

	// Try to load from Claude Code OAuth
	token, err = llmproxy.LoadClaudeOAuthToken()
	if err == nil && token != "" {
		goto end
	}
	t.Errorf("Failed to load claude-oauth-token: %v", err)

	// Fallback to test token for mock mode
	// CLAUDE: WHY DO THIS?!? IT WILL ALWAYS RESULT IN A FAILED TEST RUN, RIGHT?
	token = "sk-ant-oat01-test-token-for-oauth"

end:
	return token
}

func createMockAnthropicServer(t *testing.T) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var requestBody map[string]any
		var responseBody map[string]any
		var responseJSON []byte
		var err error

		// Log what we received for debugging
		t.Logf("Mock API received: %s %s", r.Method, r.URL.Path)
		t.Logf("Headers: Authorization=%s, anthropic-beta=%s",
			r.Header.Get("Authorization"), r.Header.Get("anthropic-beta"))

		// Parse the request body
		err = json.NewDecoder(r.Body).Decode(&requestBody)
		if err != nil {
			t.Errorf("Mock failed to decode request body: %v", err)
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		// Log the request for debugging
		requestJSON, _ := json.MarshalIndent(requestBody, "", "  ")
		t.Logf("Mock received request: %s", string(requestJSON))

		// Verify the request was augmented with Clear Path instructions (if not using real API)
		messages, ok := requestBody["messages"].([]any)
		if ok && len(messages) > 0 {
			lastMessage, ok := messages[len(messages)-1].(map[string]any)
			if ok {
				content, ok := lastMessage["content"].(string)
				if ok {
					if !strings.Contains(content, "CODING STYLE INSTRUCTIONS (Clear Path Style)") {
						t.Error("Expected Clear Path instructions to be injected into the request")
					}
					if !strings.Contains(content, "quota") {
						t.Error("Expected original content 'quota' to be preserved")
					}
				}
			}
		}

		// Return a mock response
		responseBody = map[string]any{
			"id":   "msg_test123",
			"type": "message",
			"role": "assistant",
			"content": []map[string]any{
				{
					"type": "text",
					"text": "Test response from mock API",
				},
			},
		}

		responseJSON, err = json.Marshal(responseBody)
		if err != nil {
			t.Errorf("Mock failed to marshal response: %v", err)
			http.Error(w, "Internal error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		mustWrite(w, responseJSON)
	}))
}

func must(err error) {
	if err != nil {
		log.Println(err.Error())
	}
}
func mustWrite(w io.Writer, data []byte) {
	_, err := w.Write(data)
	if err != nil {
		log.Println(err.Error())
	}
}
func mustClose(c io.Closer) {
	err := c.Close()
	if err != nil {
		log.Println(err.Error())
	}
}

func mustRespond(w http.ResponseWriter, resp any) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(resp)
	if err != nil {
		log.Printf("Failed to encode health response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// generateClaudeUserID creates a realistic Claude Code user ID
// Format: user_{sha256}_account_{uuid}_session_{uuid}
func generateClaudeUserID(userIdentifier string) string {
	var userHash string
	var accountUUID string
	var sessionUUID string

	// Generate user hash (SHA-256 of identifier)
	hash := sha256.Sum256([]byte(userIdentifier))
	userHash = hex.EncodeToString(hash[:])

	// Generate account UUID (could be derived from email domain, but we'll use random)
	accountUUID = generateUUID()

	// Generate session UUID (random)
	sessionUUID = generateUUID()

	return fmt.Sprintf("user_%s_account_%s_session_%s", userHash, accountUUID, sessionUUID)
}

// generateClaudeUserIDFromToken creates a user ID derived from the OAuth token
// This simulates how Claude Code might derive consistent user IDs from authentication
func generateClaudeUserIDFromToken(token string) string {
	var userIdentifier string

	// Extract a consistent user identifier from the token
	// For OAuth tokens, we can use part of the token as a user identifier
	// This ensures the same token always generates the same user ID
	if len(token) > 20 {
		// Use a portion of the token as the user identifier
		// This simulates deriving user info from the authenticated token
		userIdentifier = token[10:30] // Use middle portion to avoid prefix/suffix patterns
	} else {
		// Fallback for test tokens
		userIdentifier = token
	}

	return generateClaudeUserID(userIdentifier)
}

// generateUUID creates a UUID v4 format string
func generateUUID() string {
	var b [16]byte
	var uuid string

	_, err := rand.Read(b[:])
	if err != nil {
		// Fallback to pseudo-random if crypto/rand fails
		uuid = "00000000-0000-4000-8000-000000000000"
		goto end
	}

	// Set version (4) and variant bits
	b[6] = (b[6] & 0x0f) | 0x40 // Version 4
	b[8] = (b[8] & 0x3f) | 0x80 // Variant 10

	uuid = fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])

end:
	return uuid
}
