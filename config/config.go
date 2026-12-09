package config

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
)

// Environment represents a predefined Cheqi API environment.
type Environment string

const (
	Test       Environment = "https://test.api.cheqi.io"
	Sandbox    Environment = "https://sandbox.api.cheqi.io"
	Production Environment = "https://api.cheqi.io"
)

// ReceiptDownloadBaseURL returns the customer-facing origin for a hosted environment.
func (env Environment) ReceiptDownloadBaseURL() string {
	switch env {
	case Production:
		return "https://receipt.cheqi.io"
	case Sandbox:
		return "https://sandbox.receipt.cheqi.io"
	case Test:
		return "https://test.receipt.cheqi.io"
	default:
		return ""
	}
}

// Config holds all configuration needed for SDK operation.
// Thread-safe and immutable after construction.
type Config struct {
	downloadBaseURL string
	httpClient      *http.Client
	apiEndpoint     string
	apiKey          string
	privateKey      string
	timeoutSeconds  int
	maxRetries      int
	logger          *log.Logger
}

func (c *Config) ReceiptDownloadBaseURL() string              { return c.downloadBaseURL }
func (c *Config) HTTPClient() *http.Client                    { return c.httpClient }
func (b *Builder) ReceiptDownloadBaseURL(url string) *Builder { b.downloadBaseURL = url; return b }
func (b *Builder) HTTPClient(client *http.Client) *Builder    { b.httpClient = client; return b }
func (c *Config) APIEndpoint() string                         { return c.apiEndpoint }
func (c *Config) APIKey() string                              { return c.apiKey }
func (c *Config) PrivateKey() string                          { return c.privateKey }
func (c *Config) TimeoutSeconds() int                         { return c.timeoutSeconds }
func (c *Config) MaxRetries() int                             { return c.maxRetries }
func (c *Config) Logger() *log.Logger                         { return c.logger }

// Builder constructs a Config instance.
type Builder struct {
	downloadBaseURL string
	httpClient      *http.Client
	apiEndpoint     string
	apiKey          string
	privateKey      string
	timeoutSeconds  int
	maxRetries      int
	logger          *log.Logger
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

func (b *Builder) Logger(logger *log.Logger) *Builder {
	b.logger = logger
	return b
}

// Build validates the configuration and returns an immutable Config.
func (b *Builder) Build() (*Config, error) {
	if strings.TrimSpace(b.apiEndpoint) == "" {
		return nil, errors.New("API endpoint must be set using APIEndpoint or CustomAPIEndpoint")
	}

	if b.timeoutSeconds <= 0 {
		return nil, fmt.Errorf("timeout must be positive, got: %d", b.timeoutSeconds)
	}

	if b.maxRetries < 0 {
		return nil, fmt.Errorf("max retries cannot be negative, got: %d", b.maxRetries)
	}

	downloadURL := b.downloadBaseURL
	if downloadURL == "" {
		downloadURL = Environment(b.apiEndpoint).ReceiptDownloadBaseURL()
	}
	cfg := &Config{downloadBaseURL: downloadURL, httpClient: b.httpClient,
		apiEndpoint:    b.apiEndpoint,
		apiKey:         b.apiKey,
		privateKey:     b.privateKey,
		timeoutSeconds: b.timeoutSeconds,
		maxRetries:     b.maxRetries,
		logger:         b.logger,
	}

	return cfg, nil
}
