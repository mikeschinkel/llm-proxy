package llmproxy

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

type RequestLogger struct {
	filename string
	file     *os.File
}

func NewRequestLogger(filename string) (logger *RequestLogger, err error) {
	if filename == "" {
		filename = "log/requests.log"
	}

	logger = &RequestLogger{filename: filename}
	logger.file, err = os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		goto end
	}

end:
	return logger, err
}

func (l *RequestLogger) LogRequestToProxy(req interface{}) {
	var jsonData []byte
	var err error

	if l.file == nil {
		goto end
	}

	jsonData, err = json.MarshalIndent(req, "", "  ")
	if err != nil {
		log.Printf("Failed to marshal request to proxy: %v", err)
		goto end
	}

	_, err = fmt.Fprintf(l.file, "===============================================\n")
	if err != nil {
		goto end
	}
	_, err = fmt.Fprintf(l.file, "%s - REQUEST TO PROXY\n", time.Now().Format("2006-01-02 15:04:05.000"))
	if err != nil {
		goto end
	}
	_, err = fmt.Fprintf(l.file, "===============================================\n")
	if err != nil {
		goto end
	}
	_, err = l.file.Write(jsonData)
	if err != nil {
		goto end
	}
	_, err = fmt.Fprintf(l.file, "\n\n")
	if err != nil {
		goto end
	}

	err = l.file.Sync()

end:
	if err != nil {
		log.Printf("Failed to log request to proxy: %v", err)
	}
}

func (l *RequestLogger) LogResponseFromAPI(resp interface{}) {
	var jsonData []byte
	var err error

	if l.file == nil {
		goto end
	}

	jsonData, err = json.MarshalIndent(resp, "", "  ")
	if err != nil {
		log.Printf("Failed to marshal response from API: %v", err)
		goto end
	}

	_, err = fmt.Fprintf(l.file, "-----------------------------------------------\n")
	if err != nil {
		goto end
	}
	_, err = fmt.Fprintf(l.file, "%s - RESPONSE FROM CLAUDE API\n", time.Now().Format("2006-01-02 15:04:05.000"))
	if err != nil {
		goto end
	}
	_, err = fmt.Fprintf(l.file, "-----------------------------------------------\n")
	if err != nil {
		goto end
	}
	_, err = l.file.Write(jsonData)
	if err != nil {
		goto end
	}
	_, err = fmt.Fprintf(l.file, "\n\n")
	if err != nil {
		goto end
	}

	err = l.file.Sync()

end:
	if err != nil {
		log.Printf("Failed to log response from API: %v", err)
	}
}

func (l *RequestLogger) LogErrorResponse(resp interface{}) {
	var jsonData []byte
	var err error

	if l.file == nil {
		goto end
	}

	jsonData, err = json.MarshalIndent(resp, "", "  ")
	if err != nil {
		log.Printf("Failed to marshal error response: %v", err)
		goto end
	}

	_, err = fmt.Fprintf(l.file, "-----------------------------------------------\n")
	if err != nil {
		goto end
	}
	_, err = fmt.Fprintf(l.file, "%s - ERROR RESPONSE\n", time.Now().Format("2006-01-02 15:04:05.000"))
	if err != nil {
		goto end
	}
	_, err = fmt.Fprintf(l.file, "-----------------------------------------------\n")
	if err != nil {
		goto end
	}
	_, err = l.file.Write(jsonData)
	if err != nil {
		goto end
	}
	_, err = fmt.Fprintf(l.file, "\n\n")
	if err != nil {
		goto end
	}

	err = l.file.Sync()

end:
	if err != nil {
		log.Printf("Failed to log error response: %v", err)
	}
}

func (l *RequestLogger) Close() error {
	if l.file == nil {
		return nil
	}
	return l.file.Close()
}

// Legacy logger for backwards compatibility during transition
type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Request   any       `json:"request,omitempty"`
	Response  any       `json:"response,omitempty"`
	Error     string    `json:"error,omitempty"`
}

type Logger struct {
	initialized bool
	filename    string
	file        *os.File
}

func NewLogger(filename string) *Logger {
	if filename == "" {
		filename = "log/claude-proxy.log"
	}

	return &Logger{filename: filename}
}

func (l *Logger) Initialize() (err error) {
	l.file, err = os.OpenFile(l.filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		goto end
	}
	l.initialized = true
end:
	return err
}

func (l *Logger) LogInteraction(entryType string, req, resp any, err error) {
	// Legacy method - keeping for backwards compatibility during transition
	// Most logging will move to RequestLogger
}

func (l *Logger) Close() error {
	if l.file == nil {
		return nil
	}
	return l.file.Close()
}
