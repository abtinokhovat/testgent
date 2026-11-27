package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
)

type config struct {
	BaseURL         string `json:"base_url"`
	Model           string `json:"model"`
	APIKeyEnv       string `json:"api_key_env"`
	MaxTokens       int    `json:"max_tokens"`
	ReasoningEffort string `json:"reasoning_effort"`

	apiKey string
}

func loadConfig(path string) (config, error) {
	var settings config
	data, err := os.ReadFile(path)
	if err != nil {
		return settings, fmt.Errorf("read config: %w", err)
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return settings, fmt.Errorf("parse config %q: %w", path, err)
	}
	settings.BaseURL = strings.TrimRight(strings.TrimSpace(settings.BaseURL), "/")
	endpoint, err := url.Parse(settings.BaseURL)
	if err != nil || endpoint.Hostname() == "" || (endpoint.Scheme != "https" && endpoint.Scheme != "http") ||
		endpoint.User != nil || endpoint.RawQuery != "" || endpoint.ForceQuery || endpoint.Fragment != "" {
		return settings, fmt.Errorf("config base_url must be an HTTP(S) API base URL without credentials, query, or fragment")
	}
	settings.Model = strings.TrimSpace(settings.Model)
	if settings.Model == "" {
		return settings, fmt.Errorf("config model is required")
	}
	if settings.MaxTokens < 0 {
		return settings, fmt.Errorf("config max_tokens must be zero or positive")
	}
	if settings.APIKeyEnv != "" {
		settings.apiKey = strings.TrimSpace(os.Getenv(settings.APIKeyEnv))
		if settings.apiKey == "" {
			return settings, fmt.Errorf("set %s before running the agent", settings.APIKeyEnv)
		}
	}
	return settings, nil
}
