package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/NealST/repo2skills/generate/model"
)

type Client interface {
	GenerateSummary(code string) (string, error)
	GenerateDescription(content string) (string, error)
}

func NewClient(config model.LLMConfig) (Client, error) {
	baseURL := normalizeURL(config.BaseURL)
	if baseURL == "" {
		return nil, fmt.Errorf("base URL is required for LLM provider %s", config.Provider)
	}

	switch config.Provider {
	case "ollama":
		return &OllamaClient{
			BaseURL: baseURL,
			Model:   config.Model,
		}, nil
	case "openai":
		return &OpenAIClient{
			BaseURL: baseURL,
			Model:   config.Model,
			APIKey:  config.APIKey,
		}, nil
	default:
		return nil, fmt.Errorf("unsupported LLM provider: %s", config.Provider)
	}
}

func normalizeURL(url string) string {
	url = strings.TrimSpace(url)
	if url == "" {
		return ""
	}
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		// Default to http for localhost, https otherwise (heuristic)
		if strings.Contains(url, "localhost") || strings.Contains(url, "127.0.0.1") {
			return "http://" + url
		}
		return "https://" + url
	}
	return url
}

// --- Ollama Client ---

type OllamaClient struct {
	BaseURL string
	Model   string
}

func (c *OllamaClient) GenerateSummary(code string) (string, error) {
	prompt := fmt.Sprintf("Summarize the following code in one concise sentence, focusing on its responsibility. Do not include 'This code' or 'This file'. Just the summary.\n\nCode:\n```\n%s\n```", code)

	return c.generate(prompt)
}

func (c *OllamaClient) GenerateDescription(content string) (string, error) {
	prompt := fmt.Sprintf("Summarize the following markdown content into a single short sentence suitable for a 'description' metadata field. Do not include 'This file' or 'This module'. Just the description.\n\nContent:\n```\n%s\n```", content)

	return c.generate(prompt)
}

func (c *OllamaClient) generate(prompt string) (string, error) {
	reqBody := map[string]interface{}{
		"model":  c.Model,
		"prompt": prompt,
		"stream": false,
	}
	jsonBody, _ := json.Marshal(reqBody)

	url := fmt.Sprintf("%s/api/generate", c.BaseURL)
	fmt.Printf("      🚀 [LLM] Requesting Ollama: %s (Model: %s)\n", url, c.Model)
	startTime := time.Now()

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonBody))
	duration := time.Since(startTime)

	if err != nil {
		fmt.Printf("      ❌ [LLM] Request Failed (%v): %v\n", duration, err)
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("      ❌ [LLM] API Error (%v): Status %s\n", duration, resp.Status)
		return "", fmt.Errorf("ollama api error: %s", resp.Status)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if response, ok := result["response"].(string); ok {
		fmt.Printf("      ✅ [LLM] Success (%v)\n", duration)
		return strings.TrimSpace(response), nil
	}
	return "", fmt.Errorf("invalid response format from ollama")
}

// --- OpenAI Client ---

type OpenAIClient struct {
	BaseURL string
	Model   string
	APIKey  string
}

func (c *OpenAIClient) GenerateSummary(code string) (string, error) {
	prompt := fmt.Sprintf("Summarize the following code in one concise sentence, focusing on its responsibility. Do not include 'This code' or 'This file'. Just the summary.\n\nCode:\n```\n%s\n```", code)

	return c.generate(prompt)
}

func (c *OpenAIClient) GenerateDescription(content string) (string, error) {
	prompt := fmt.Sprintf("Summarize the following markdown content into a single short sentence suitable for a 'description' metadata field. Do not include 'This file' or 'This module'. Just the description.\n\nContent:\n```\n%s\n```", content)

	return c.generate(prompt)
}

func (c *OpenAIClient) generate(prompt string) (string, error) {
	reqBody := map[string]interface{}{
		"model": c.Model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}
	jsonBody, _ := json.Marshal(reqBody)

	url := fmt.Sprintf("%s/v1/chat/completions", c.BaseURL)
	fmt.Printf("      🚀 [LLM] Requesting OpenAI: %s (Model: %s)\n", url, c.Model)
	startTime := time.Now()

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.APIKey))

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	duration := time.Since(startTime)

	if err != nil {
		fmt.Printf("      ❌ [LLM] Request Failed (%v): %v\n", duration, err)
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("      ❌ [LLM] API Error (%v): Status %s\n", duration, resp.Status)
		return "", fmt.Errorf("openai api error: %s - %s", resp.Status, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	// Extract content from choices[0].message.content
	if choices, ok := result["choices"].([]interface{}); ok && len(choices) > 0 {
		if choice, ok := choices[0].(map[string]interface{}); ok {
			if message, ok := choice["message"].(map[string]interface{}); ok {
				if content, ok := message["content"].(string); ok {
					fmt.Printf("      ✅ [LLM] Success (%v)\n", duration)
					return strings.TrimSpace(content), nil
				}
			}
		}
	}

	return "", fmt.Errorf("invalid response format from openai")
}
