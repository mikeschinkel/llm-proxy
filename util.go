package llmproxy

import (
	"io"
	"log"
	"os"
	"strings"
)

func mustClose(c io.Closer) {
	err := c.Close()
	if err != nil {
		log.Println(err.Error())
	}
}

// isOAuthToken checks if the token is a Claude Code OAuth token
func isOAuthToken(token string) bool {
	var oauthPrefix string
	
	oauthPrefix = os.Getenv("ANTHROPIC_OAUTH_TOKEN_PREFIX")
	if oauthPrefix == "" {
		oauthPrefix = "sk-ant-oat01-"
	}
	
	return strings.HasPrefix(token, oauthPrefix)
}
