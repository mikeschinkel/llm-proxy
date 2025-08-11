package llmproxy

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

type server = http.Server
type Proxy struct {
	*server
	initialized   bool
	config        Config
	logger        *Logger
	requestLogger *RequestLogger
	filters       []PromptFilter
	client        *http.Client
}

func NewProxy(config Config) (proxy *Proxy) {
	var mux *http.ServeMux

	proxy = &Proxy{
		config: config,
		logger: NewLogger(config.LogFile),
		client: &http.Client{Timeout: 30 * time.Second},
		filters: []PromptFilter{
			&promptFilter{},
		},
	}
	
	// Initialize request logger (ignore error for now)
	proxy.requestLogger, _ = NewRequestLogger("log/requests.log")

	mux = http.NewServeMux()
	mux.HandleFunc("POST /v1/messages", proxy.handlePOSTMessages)
	mux.HandleFunc("/v1/chat/completions", proxy.handleChatCompletions)
	mux.HandleFunc("/v1/models", proxy.handleModels)
	mux.HandleFunc("/health", proxy.handleHealth)
	mux.HandleFunc("/", proxy.handleCatchAll)

	proxy.server = &http.Server{
		Addr:         config.ListenAddr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 300 * time.Second, // Longer timeout for streaming
	}
	return proxy
}

func (p *Proxy) ListenAndServe() (err error) {
	if !p.initialized {
		err = errors.New("proxy not initialized")
		goto end
	}
	err = p.server.ListenAndServe()
end:
	return err
}

func (p *Proxy) Initialize() (err error) {
	err = p.logger.Initialize()
	if err != nil {
		goto end
	}
	p.initialized = true
end:
	return err
}

func (p *Proxy) handlePOSTMessages(w http.ResponseWriter, r *http.Request) {
	var body []byte
	var originalReq AnthropicMessageRequest
	var augmentedReq *AnthropicMessageRequest
	var resp *http.Response
	var err error

	body, err = io.ReadAll(r.Body)
	if err != nil {
		p.logger.LogInteraction("request_read_error", nil, nil, err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		goto end
	}

	err = json.Unmarshal(body, &originalReq)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		goto end
	}

	// Log the request to proxy
	if p.requestLogger != nil {
		p.requestLogger.LogRequestToProxy(originalReq)
	}

	augmentedReq = p.augmentAnthropicRequest(&originalReq)

	resp, err = p.forwardAnthropicRequest(r.Context(), augmentedReq)
	if err != nil {
		p.logger.LogInteraction("forward_error", augmentedReq, nil, err)
		http.Error(w, "Failed to forward request", http.StatusInternalServerError)
		goto end
	}
	defer mustClose(resp.Body)

	if resp.StatusCode != http.StatusOK {
		var errorBody []byte
		var errorResponse map[string]any
		
		errorBody, _ = io.ReadAll(resp.Body)
		
		// Log error response
		if p.requestLogger != nil {
			json.Unmarshal(errorBody, &errorResponse)
			if errorResponse != nil {
				p.requestLogger.LogErrorResponse(errorResponse)
			}
		}
		
		http.Error(w, string(errorBody), resp.StatusCode)
		goto end
	}

	// Handle streaming vs non-streaming response
	if augmentedReq.Stream {
		p.handleAnthropicStreamingResponse(w, resp, &originalReq)
		goto end
	}

	p.handleAnthropicNonStreamingResponse(w, resp, &originalReq)

end:
}
func (p *Proxy) augmentAnthropicRequest(req *AnthropicMessageRequest) (modifiedReq *AnthropicMessageRequest) {
	//	var lastMessage *AnthropicMessage
	//	var content string
	//
	//	// Create a copy of the request
	//	modifiedReq = &AnthropicMessageRequest{
	//		Model:     req.Model,
	//		Messages:  make([]AnthropicMessage, len(req.Messages)),
	//		MaxTokens: req.MaxTokens,
	//		Stream:    req.Stream,
	//		System:    req.System,
	//	}
	//
	//	copy(modifiedReq.Messages, req.Messages)
	//
	//	if len(modifiedReq.Messages) == 0 {
	//		goto end
	//	}
	//
	//	// Get the last user message
	//	lastMessage = &modifiedReq.Messages[len(modifiedReq.Messages)-1]
	//	if lastMessage.Role != "user" {
	//		goto end
	//	}
	//
	//	// Add Clear Path instructions to the content
	//	content = addedInstructions
	//	lastMessage.Content = FlexibleString(content)
	//
	//end:
	//	return modifiedReq
	return req
}

func (p *Proxy) forwardAnthropicRequest(ctx context.Context, req *AnthropicMessageRequest) (resp *http.Response, err error) {
	var isOAuth bool

	isOAuth = isOAuthToken(p.config.AnthropicAPIKey)
	if !isOAuth {
		resp, err = p.makeAnthropicRequest(ctx, req, false)
		goto end
	}

	// Try OAuth with beta header first (most likely to work)
	resp, err = p.makeAnthropicRequest(ctx, req, true)
	if err != nil {
		goto end
	}
	if resp.StatusCode == 200 {
		goto end
	}

	// Log the beta header attempt
	p.logger.LogInteraction("oauth_beta_failed", req, map[string]any{
		"status_code":     resp.StatusCode,
		"beta_version":    p.config.OAuthBetaVersion,
		"trying_fallback": true,
	}, nil)

	// Close previous response
	mustClose(resp.Body)

	// Fallback: try without beta header
	resp, err = p.makeAnthropicRequest(ctx, req, false)
	if err != nil {
		goto end
	}

	// Log fallback result
	if resp.StatusCode == 200 {
		p.logger.LogInteraction("oauth_fallback_success", req, map[string]any{
			"status_code": resp.StatusCode,
		}, nil)
	}

end:
	return resp, err
}

func (p *Proxy) makeAnthropicRequest(ctx context.Context, req *AnthropicMessageRequest, useBetaHeader bool) (resp *http.Response, err error) {
	var jsonData []byte
	var httpReq *http.Request

	jsonData, err = json.Marshal(req)
	if err != nil {
		goto end
	}

	httpReq, err = http.NewRequestWithContext(ctx, "POST", p.config.TargetURL+"/v1/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		goto end
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.config.AnthropicAPIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	if useBetaHeader {
		httpReq.Header.Set("anthropic-beta", p.config.OAuthBetaVersion)
	}

	resp, err = p.client.Do(httpReq)

end:
	return resp, err
}

func (p *Proxy) handleAnthropicNonStreamingResponse(w http.ResponseWriter, resp *http.Response, originalReq *AnthropicMessageRequest) {
	var body []byte
	var responseData map[string]any
	var err error

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read response", http.StatusInternalServerError)
		goto end
	}

	// Log successful response
	if p.requestLogger != nil {
		err = json.Unmarshal(body, &responseData)
		if err == nil && responseData != nil {
			p.requestLogger.LogResponseFromAPI(responseData)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(body)

end:
}

func (p *Proxy) handleAnthropicStreamingResponse(w http.ResponseWriter, resp *http.Response, originalReq *AnthropicMessageRequest) {
	var scanner *bufio.Scanner
	var line string
	var data string
	var err error
	var responseData map[string]any

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	scanner = bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		line = scanner.Text()

		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data = strings.TrimPrefix(line, "data: ")

		if data == "[DONE]" {
			_, err = fmt.Fprintf(w, "data: [DONE]\n\n")
			goto end
		}

		// Log the actual JSON chunk from Claude API
		if p.requestLogger != nil {
			err = json.Unmarshal([]byte(data), &responseData)
			if err == nil && responseData != nil {
				p.requestLogger.LogResponseFromAPI(responseData)
			}
		}

		_, err = fmt.Fprintf(w, "data: %s\n\n", data)
		if err != nil {
			goto end
		}

		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}

end:
}

func (p *Proxy) handleCatchAll(w http.ResponseWriter, r *http.Request) {
	log.Printf("Unhandled request: %s %s", r.Method, r.URL.Path)
	p.logger.LogInteraction("unhandled_request", map[string]string{
		"method": r.Method,
		"path":   r.URL.Path,
		"query":  r.URL.RawQuery,
	}, nil, nil)

	http.Error(w, fmt.Sprintf("Endpoint not implemented: %s %s", r.Method, r.URL.Path), 404)
}

func (p *Proxy) augmentRequest(req *ChatCompletionRequest) (result *ChatCompletionRequest) {
	result = req

	// Apply all filters in sequence
	for _, filter := range p.filters {
		result = filter.Filter(result)
	}

	return result
}

func (p *Proxy) forwardRequest(ctx context.Context, req *ChatCompletionRequest) (resp *http.Response, err error) {
	var isOAuth bool

	isOAuth = isOAuthToken(p.config.AnthropicAPIKey)
	if !isOAuth {
		resp, err = p.makeChatCompletionRequest(ctx, req, false)
		goto end
	}

	// Try OAuth with beta header first
	resp, err = p.makeChatCompletionRequest(ctx, req, true)
	if err != nil {
		goto end
	}
	if resp.StatusCode == 200 {
		goto end
	}

	// Log the beta header attempt
	p.logger.LogInteraction("oauth_beta_failed", req, map[string]any{
		"status_code":     resp.StatusCode,
		"beta_version":    p.config.OAuthBetaVersion,
		"trying_fallback": true,
	}, nil)

	// Close previous response
	mustClose(resp.Body)

	// Fallback: try without beta header
	resp, err = p.makeChatCompletionRequest(ctx, req, false)
	if err != nil {
		goto end
	}

	// Log fallback result
	if resp.StatusCode == 200 {
		p.logger.LogInteraction("oauth_fallback_success", req, map[string]any{
			"status_code": resp.StatusCode,
		}, nil)
	}

end:
	return resp, err
}

func (p *Proxy) makeChatCompletionRequest(ctx context.Context, req *ChatCompletionRequest, useBetaHeader bool) (resp *http.Response, err error) {
	var jsonData []byte
	var httpReq *http.Request

	jsonData, err = json.Marshal(req)
	if err != nil {
		goto end
	}

	httpReq, err = http.NewRequestWithContext(ctx, "POST", p.config.TargetURL+"/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		goto end
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.config.AnthropicAPIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	if useBetaHeader {
		httpReq.Header.Set("anthropic-beta", p.config.OAuthBetaVersion)
	}

	resp, err = p.client.Do(httpReq)

end:
	return resp, err
}

func (p *Proxy) handleStreamingResponse(w http.ResponseWriter, resp *http.Response, originalReq *ChatCompletionRequest) {
	var scanner *bufio.Scanner
	var line string
	var data string
	var chunk StreamChunk
	var err error

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	scanner = bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		line = scanner.Text()

		if !strings.HasPrefix(line, "data: ") {
			continue
		}

		data = strings.TrimPrefix(line, "data: ")

		if data == "[DONE]" {
			_, err = fmt.Fprintf(w, "data: [DONE]\n\n")
			if err != nil {
				p.logger.LogInteraction("stream_error", originalReq, nil, err)
			}
			goto end
		}

		err = json.Unmarshal([]byte(data), &chunk)
		if err != nil {
			p.logger.LogInteraction("stream_parse_error", originalReq, data, err)
			continue
		}

		p.logger.LogInteraction("stream_chunk", originalReq, chunk, nil)

		_, err = fmt.Fprintf(w, "data: %s\n\n", data)
		if err != nil {
			p.logger.LogInteraction("stream_write_error", originalReq, nil, err)
			goto end
		}

		if flusher, ok := w.(http.Flusher); ok {
			flusher.Flush()
		}
	}

end:
	if scanner.Err() != nil {
		p.logger.LogInteraction("stream_scan_error", originalReq, nil, scanner.Err())
	}
}

func (p *Proxy) handleNonStreamingResponse(w http.ResponseWriter, resp *http.Response, originalReq *ChatCompletionRequest) {
	var body []byte
	var chatResp ChatCompletionResponse
	var err error

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		p.logger.LogInteraction("response_read_error", originalReq, nil, err)
		http.Error(w, "Failed to read response", http.StatusInternalServerError)
		goto end
	}

	err = json.Unmarshal(body, &chatResp)
	if err != nil {
		p.logger.LogInteraction("response_parse_error", originalReq, string(body), err)
		http.Error(w, "Failed to parse response", http.StatusInternalServerError)
		goto end
	}

	p.logger.LogInteraction("response", originalReq, chatResp, nil)

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(body)
	if err != nil {
		p.logger.LogInteraction("response_write_error", originalReq, nil, err)
	}

end:
}

func (p *Proxy) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	var body []byte
	var originalReq ChatCompletionRequest
	var augmentedReq *ChatCompletionRequest
	var resp *http.Response
	var err error

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		goto end
	}

	body, err = io.ReadAll(r.Body)
	if err != nil {
		p.logger.LogInteraction("request_read_error", nil, nil, err)
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		goto end
	}

	err = json.Unmarshal(body, &originalReq)
	if err != nil {
		p.logger.LogInteraction("request_parse_error", string(body), nil, err)
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		goto end
	}

	p.logger.LogInteraction("original_request", originalReq, nil, nil)

	augmentedReq = p.augmentRequest(&originalReq)
	p.logger.LogInteraction("augmented_request", augmentedReq, nil, nil)

	resp, err = p.forwardRequest(r.Context(), augmentedReq)
	if err != nil {
		p.logger.LogInteraction("forward_error", augmentedReq, nil, err)
		http.Error(w, "Failed to forward request", http.StatusInternalServerError)
		goto end
	}
	defer mustClose(resp.Body)

	if resp.StatusCode != http.StatusOK {
		var errorBody []byte
		var errorResponse map[string]any
		
		errorBody, _ = io.ReadAll(resp.Body)
		
		// Log error response
		if p.requestLogger != nil {
			json.Unmarshal(errorBody, &errorResponse)
			if errorResponse != nil {
				p.requestLogger.LogErrorResponse(errorResponse)
			}
		}
		
		http.Error(w, string(errorBody), resp.StatusCode)
		goto end
	}

	if augmentedReq.Stream {
		p.handleStreamingResponse(w, resp, &originalReq)
		goto end
	}

	p.handleNonStreamingResponse(w, resp, &originalReq)

end:
}

func (p *Proxy) handleModels(w http.ResponseWriter, r *http.Request) {
	var modelsResp any

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		goto end
	}

	// Return a simple models list that matches OpenAI format
	modelsResp = map[string]any{
		"object": "list",
		"data": []map[string]any{
			{
				"id":       "claude-3-opus-20240229",
				"object":   "model",
				"created":  time.Now().Unix(),
				"owned_by": "anthropic",
			},
			{
				"id":       "claude-3-sonnet-20240229",
				"object":   "model",
				"created":  time.Now().Unix(),
				"owned_by": "anthropic",
			},
			{
				"id":       "claude-3-haiku-20240307",
				"object":   "model",
				"created":  time.Now().Unix(),
				"owned_by": "anthropic",
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	p.Respond(w, modelsResp)

end:
}

func (p *Proxy) handleHealth(w http.ResponseWriter, _ *http.Request) {
	var healthResp map[string]any

	healthResp = map[string]any{
		"status":    "healthy",
		"timestamp": time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	p.Respond(w, healthResp)

}

func (p *Proxy) Close() error {
	var err error
	
	if p.logger != nil {
		err = p.logger.Close()
	}
	
	if p.requestLogger != nil {
		if closeErr := p.requestLogger.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}
	
	return err
}

func (p *Proxy) Respond(w http.ResponseWriter, resp any) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(resp)
	if err != nil {
		log.Printf("Failed to encode health response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}
