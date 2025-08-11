package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	llmproxy "github.com/mikeschinkel/llm-proxy"
)

func main() {
	var apiKey string
	var oauthToken string
	var err error

	fmt.Printf("=== Claude Code Authentication Debug ===\n\n")

	// Check environment variable
	apiKey = os.Getenv("ANTHROPIC_API_KEY")
	if apiKey != "" {
		fmt.Printf("✓ ANTHROPIC_API_KEY found: %s...%s\n",
			truncateToken(apiKey, 8), truncateToken(apiKey[len(apiKey)-8:], 8))
		testToken("API Key", apiKey)
		goto end
	}
	fmt.Println("✗ ANTHROPIC_API_KEY not set")

	// Check OAuth token
	fmt.Println("\nTrying OAuth credentials...")
	oauthToken, err = llmproxy.LoadClaudeOAuthToken()
	if err != nil {
		fmt.Printf("✗ OAuth token load failed: %v\n", err)
		goto end
	}

	if oauthToken == "" {
		fmt.Println("✗ OAuth token is empty")
		goto end
	}

	fmt.Printf("✓ OAuth token found: %s...%s\n",
		truncateToken(oauthToken, 8), truncateToken(oauthToken[len(oauthToken)-8:], 8))

	testToken("OAuth Token", oauthToken)

end:
}

func truncateToken(token string, length int) string {
	if len(token) <= length {
		return token
	}
	return token[:length]
}

func testToken(tokenType, token string) {
	var testReq map[string]any
	var jsonData []byte
	var req *http.Request
	var resp *http.Response
	var respBody []byte
	var err error
	var client *http.Client

	fmt.Printf("\nTesting %s against Anthropic API...\n", tokenType)

	testReq = map[string]any{
		"model":      "claude-3-5-haiku-20241022",
		"max_tokens": 10,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": "Hi",
			},
		},
	}

	jsonData, err = json.Marshal(testReq)
	if err != nil {
		fmt.Printf("✗ Failed to marshal test request: %v\n", err)
		goto end
	}

	req, err = http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("✗ Failed to create request: %v\n", err)
		goto end
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("anthropic-version", "2023-06-01")

	// Add OAuth beta header for OAuth tokens
	if strings.HasPrefix(token, "sk-ant-oat01-") {
		betaVersion := os.Getenv("ANTHROPIC_OAUTH_BETA_VERSION")
		if betaVersion == "" {
			betaVersion = "oauth-2025-04-20"
		}
		req.Header.Set("anthropic-beta", betaVersion)
		fmt.Printf("Using OAuth authentication with beta header: %s\n", betaVersion)
	}

	client = &http.Client{Timeout: 10 * time.Second}
	resp, err = client.Do(req)
	if err != nil {
		fmt.Printf("✗ Request failed: %v\n", err)
		goto end
	}
	defer func() {
		if resp.Body != nil {
			mustClose(resp.Body)
		}
	}()

	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("✗ Failed to read response: %v\n", err)
		goto end
	}

	fmt.Printf("Response Status: %d %s\n", resp.StatusCode, resp.Status)

	if resp.StatusCode == 200 {
		fmt.Printf("✓ %s is valid!\n", tokenType)
		goto end
	}

	if resp.StatusCode == 401 {
		fmt.Printf("✗ %s is invalid (401 Unauthorized)\n", tokenType)
	} else {
		fmt.Printf("✗ Unexpected response: %d\n", resp.StatusCode)
	}

	// Show the error response
	if len(respBody) > 0 {
		fmt.Printf("Error response: %s\n", string(respBody))
	}

end:
}
