package test

import (
	"fmt"
	"log"
	"testing"

	llmproxy "github.com/mikeschinkel/llm-proxy"
)

func TestOAuth(t *testing.T) {
	var token string
	var err error

	fmt.Println("Testing Claude Code OAuth credential access...")

	token, err = llmproxy.LoadClaudeOAuthToken()
	if err != nil {
		log.Fatalf("Failed to get OAuth token: %v", err)
	}

	// Don't print the full token for security
	if len(token) > 20 {
		fmt.Printf("✅ Successfully retrieved OAuth token: %s...%s\n",
			token[:10], token[len(token)-10:])
	} else {
		fmt.Printf("✅ Successfully retrieved token (length: %d)\n", len(token))
	}

	fmt.Println("✅ OAuth credentials are working!")
	fmt.Println("You can run the proxy without setting ANTHROPIC_API_KEY")
}
