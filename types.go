package llmproxy

import (
	"encoding/json"
)

// FlexibleString can unmarshal both string and array of objects with text content
type FlexibleString string

func (fs *FlexibleString) UnmarshalJSON(data []byte) error {
	var str string
	var arr []map[string]any
	var result string

	err := json.Unmarshal(data, &str)
	if err == nil {
		*fs = FlexibleString(str)
		goto end
	}

	err = json.Unmarshal(data, &arr)
	if err != nil {
		goto end
	}

	for _, item := range arr {
		if text, ok := item["text"].(string); ok {
			result += text
		} else if textType, ok := item["type"].(string); ok && textType == "text" {
			if text, ok := item["text"].(string); ok {
				result += text
			}
		}
	}
	*fs = FlexibleString(result)

end:
	return err
}

type ChatCompletionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatCompletionRequest struct {
	Model       string                  `json:"model"`
	Messages    []ChatCompletionMessage `json:"messages"`
	MaxTokens   int                     `json:"max_tokens,omitempty"`
	Temperature float64                 `json:"temperature,omitempty"`
	Stream      bool                    `json:"stream,omitempty"`
	Stop        []string                `json:"stop,omitempty"`
}

type ChatCompletionChoice struct {
	Index   int                    `json:"index"`
	Message ChatCompletionMessage  `json:"message,omitempty"`
	Delta   *ChatCompletionMessage `json:"delta,omitempty"`
}

type ChatCompletionResponse struct {
	ID      string                 `json:"id"`
	Object  string                 `json:"object"`
	Created int64                  `json:"created"`
	Model   string                 `json:"model"`
	Choices []ChatCompletionChoice `json:"choices"`
}

type StreamChunk struct {
	ID      string                 `json:"id"`
	Object  string                 `json:"object"`
	Created int64                  `json:"created"`
	Model   string                 `json:"model"`
	Choices []ChatCompletionChoice `json:"choices"`
}

type AnthropicMessageRequest struct {
	Model     string             `json:"model"`
	Messages  []AnthropicMessage `json:"messages"`
	MaxTokens int                `json:"max_tokens,omitempty"`
	Stream    bool               `json:"stream,omitempty"`
	System    FlexibleString     `json:"system,omitempty"`
}

type AnthropicMessage struct {
	Role    string         `json:"role"`
	Content FlexibleString `json:"content"`
}
