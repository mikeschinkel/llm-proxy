package main

import (
	"log"

	llmproxy "github.com/mikeschinkel/llm-proxy"
)

func main() {
	var config llmproxy.Config
	var proxy *llmproxy.Proxy
	var err error

	config = llmproxy.LoadConfig()

	proxy = llmproxy.NewProxy(config)
	err = proxy.Initialize()
	if err != nil {
		log.Fatalf("Failed to create proxy: %v", err)
	}
	defer mustClose(proxy)

	log.Printf("Starting Claude Code LLM Gateway Proxy on %s", config.ListenAddr)
	log.Printf("Proxying to: %s", config.TargetURL)
	log.Printf("Logging to: %s", config.LogFile)

	err = proxy.ListenAndServe()
	if err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
