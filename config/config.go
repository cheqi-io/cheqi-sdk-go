package config

import (
	"errors"
	"fmt"
	"log"
	"strings"
)

// Environment represents a predefined Cheqi API environment.
type Environment string

const (
	Sandbox    Environment = "https://sandbox.api.cheqi.io"
	Production Environment = "https://api.cheqi.io"
)

// Config holds all configuration needed for SDK operation.
// Thread-safe and immutable after construction.
type Config struct {
	apiEndpoint    string
	apiKey         string
	privateKey     string
	timeoutSeconds int
	maxRetries     int
}

func (c *Config) APIEndpoint() string  { return c.apiEndpoint }
func (c *Config) APIKey() string       { return c.apiKey }
func (c *Config) PrivateKey() string   { return c.privateKey }
func (c *Config) TimeoutSeconds() int  { return c.timeoutSeconds }
func (c *Config) MaxRetries() int      { return c.maxRetries }

// Builder constructs a Config instance.
type Builder struct {
	apiEndpoint    string
	apiKey         string
	privateKey     string
	timeoutSeconds int
	maxRetries     int
}

// NewBuilder creates a new Config builder with default values.
func NewBuilder() *Builder {
	return &Builder{
		timeoutSeconds: 30,
		maxRetries:     3,
	}
}

func (b *Builder) APIEndpoint(env Environment) *Builder {
	b.apiEndpoint = string(env)
	return b
}

func (b *Builder) CustomAPIEndpoint(url string) *Builder {
	b.apiEndpoint = url
	return b
}

func (b *Builder) APIKey(apiKey string) *Builder {
	b.apiKey = apiKey
	return b
}

func (b *Builder) PrivateKey(privateKey string) *Builder {
	b.privateKey = privateKey
	return b
}

func (b *Builder) TimeoutSeconds(seconds int) *Builder {
	b.timeoutSeconds = seconds
	return b
}

func (b *Builder) MaxRetries(maxRetries int) *Builder {
	b.maxRetries = maxRetries
	return b
}

// Build validates the configuration and returns an immutable Config.
func (b *Builder) Build() (*Config, error) {
	if b.apiEndpoint == "" {
		return nil, errors.New("API endpoint must be set using APIEndpoint or CustomAPIEndpoint")
	}

	if b.apiKey == "" {
		log.Printf("[WARN] No API key configured. API calls will fail unless access tokens are provided explicitly.")
	} else if !isValidAPIKeyFormat(b.apiKey) {
		log.Printf("[WARN] API key does not match expected format (sk_live_* or sk_test_*)")
	}

	if b.timeoutSeconds <= 0 {
		return nil, fmt.Errorf("timeout must be positive, got: %d", b.timeoutSeconds)
	}
	if b.timeoutSeconds > 300 {
		log.Printf("[WARN] Timeout is very high, consider using a lower value timeout=%d", b.timeoutSeconds)
	}

	if b.maxRetries < 0 {
		return nil, fmt.Errorf("max retries cannot be negative, got: %d", b.maxRetries)
	}
	if b.maxRetries > 10 {
		log.Printf("[WARN] Max retries is very high, consider using a lower value maxRetries=%d", b.maxRetries)
	}

	cfg := &Config{
		apiEndpoint:    b.apiEndpoint,
		apiKey:         b.apiKey,
		privateKey:     b.privateKey,
		timeoutSeconds: b.timeoutSeconds,
		maxRetries:     b.maxRetries,
	}

	authMode := "None (tokens required per-call)"
	if b.apiKey != "" {
		authMode = "API Key"
	}
	log.Printf("[INFO] CheqiSDK config created endpoint=%s authMode=%s timeout=%d maxRetries=%d", b.apiEndpoint, authMode, b.timeoutSeconds, b.maxRetries)

	return cfg, nil
}

func isValidAPIKeyFormat(key string) bool {
	return strings.HasPrefix(key, "sk_live_") || strings.HasPrefix(key, "sk_test_")
}
