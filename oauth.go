package llmproxy

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

type ClaudeCredentials struct {
	ClaudeAiOauth struct {
		AccessToken  string   `json:"accessToken"`
		RefreshToken string   `json:"refreshToken"`
		ExpiresAt    int64    `json:"expiresAt"`
		Scopes       []string `json:"scopes"`
	} `json:"claudeAiOauth"`
}

func LoadClaudeOAuthToken() (token string, err error) {
	var credentials ClaudeCredentials
	var credentialsPath string
	var data []byte

	if runtime.GOOS == "darwin" {
		// Try macOS Keychain first
		token, err = getMacOSKeychainToken()
		if err == nil && token != "" {
			goto end
		}
	}

	// Try file-based credentials
	credentialsPath, err = getCredentialsPath()
	if err != nil {
		goto end
	}

	data, err = os.ReadFile(credentialsPath)
	if err != nil {
		goto end
	}

	err = json.Unmarshal(data, &credentials)
	if err != nil {
		goto end
	}

	// Check if token is expired
	if time.Now().Unix() > credentials.ClaudeAiOauth.ExpiresAt/1000 {
		err = fmt.Errorf("OAuth token expired at %v", time.Unix(credentials.ClaudeAiOauth.ExpiresAt/1000, 0))
		goto end
	}

	token = credentials.ClaudeAiOauth.AccessToken

end:
	return token, err
}

func getMacOSKeychainToken() (token string, err error) {
	var cmd *exec.Cmd
	var output []byte
	var credentials ClaudeCredentials

	cmd = exec.Command("security", "find-generic-password", "-a", os.Getenv("USER"), "-w", "-s", "Claude Code-credentials")
	output, err = cmd.Output()
	if err != nil {
		goto end
	}

	// Parse the JSON from keychain
	err = json.Unmarshal(output, &credentials)
	if err != nil {
		goto end
	}

	// Check if token is expired
	if time.Now().Unix() > credentials.ClaudeAiOauth.ExpiresAt/1000 {
		err = fmt.Errorf("OAuth token expired at %v", time.Unix(credentials.ClaudeAiOauth.ExpiresAt/1000, 0))
		goto end
	}

	token = credentials.ClaudeAiOauth.AccessToken

end:
	return token, err
}

func getCredentialsPath() (path string, err error) {
	var homeDir string
	var possiblePaths []string

	homeDir, err = os.UserHomeDir()
	if err != nil {
		goto end
	}

	possiblePaths = []string{
		filepath.Join(homeDir, ".claude", ".credentials.json"),
		filepath.Join(homeDir, ".claude", "oauth_token.json"),
		filepath.Join(homeDir, ".claude", "credentials.json"),
	}

	// Try each possible path
	for _, possiblePath := range possiblePaths {
		var info os.FileInfo
		info, err = os.Stat(possiblePath)
		if err == nil && !info.IsDir() {
			path = possiblePath
			err = nil
			goto end
		}
	}

	err = fmt.Errorf("no Claude Code credentials file found in standard locations")

end:
	return path, err
}
