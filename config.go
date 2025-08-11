package llmproxy

import (
	"log"
	"net/url"
	"os"
)

type Config struct {
	ListenAddr         string
	TargetURL          string
	LogFile            string
	AnthropicAPIKey    string
	OAuthBetaVersion   string
}

func LoadConfig() (config Config) {
	var targetURL string
	var err error
	var oauthToken string

	config = Config{
		ListenAddr:       getEnvOrDefault("LISTEN_ADDR", ":8080"),
		LogFile:          getEnvOrDefault("LOG_FILE", "log/claude-proxy.log"),
		OAuthBetaVersion: getEnvOrDefault("ANTHROPIC_OAUTH_BETA_VERSION", "oauth-2025-04-20"),
	}

	targetURL = getEnvOrDefault("TARGET_URL", "https://api.anthropic.com")
	_, err = url.Parse(targetURL)
	if err != nil {
		log.Fatalf("Invalid TARGET_URL: %v", err)
	}
	config.TargetURL = targetURL

	// Try OAuth credentials first, fall back to API key
	config.AnthropicAPIKey = os.Getenv("ANTHROPIC_API_KEY")
	if config.AnthropicAPIKey == "" {
		oauthToken, err = LoadClaudeOAuthToken()
		if err != nil {
			log.Fatalf("No authentication found. Either set ANTHROPIC_API_KEY or ensure Claude Code is authenticated with OAuth: %v", err)
		}
		config.AnthropicAPIKey = oauthToken
		log.Printf("Using Claude Code OAuth credentials")
	}

	return config
}

func getEnvOrDefault(key, defaultValue string) (value string) {
	value = os.Getenv(key)
	if value == "" {
		value = defaultValue
	}

	return value
}
