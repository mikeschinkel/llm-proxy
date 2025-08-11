#!/bin/bash

# Test script for Claude Code LLM Gateway Proxy

BASE_URL="http://localhost:8080"

echo "Testing Claude Code LLM Gateway Proxy..."
echo "Make sure the proxy is running on $BASE_URL"
echo ""

# Test health endpoint
echo "1. Testing health endpoint..."
curl -s "$BASE_URL/health" | jq . 2>/dev/null || curl -s "$BASE_URL/health"
echo ""

# Test models endpoint
echo "2. Testing models endpoint..."
curl -s "$BASE_URL/v1/models" | jq . 2>/dev/null || curl -s "$BASE_URL/v1/models"
echo ""

# Test non-streaming chat completion
echo "3. Testing non-streaming chat completion..."
curl -X POST "$BASE_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-3-sonnet-20240229",
    "messages": [
      {"role": "user", "content": "Write a simple Go function to add two numbers"}
    ],
    "max_tokens": 150,
    "stream": false
  }' | jq . 2>/dev/null || curl -X POST "$BASE_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-3-sonnet-20240229",
    "messages": [
      {"role": "user", "content": "Write a simple Go function to add two numbers"}
    ],
    "max_tokens": 150,
    "stream": false
  }'
echo ""

echo "4. Testing streaming chat completion..."
curl -X POST "$BASE_URL/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-3-sonnet-20240229",
    "messages": [
      {"role": "user", "content": "Explain goroutines in one sentence"}
    ],
    "max_tokens": 100,
    "stream": true
  }'
echo ""
echo ""

echo "Test complete!"
echo "Check the proxy logs (claude-proxy.log) to see the logged interactions."
