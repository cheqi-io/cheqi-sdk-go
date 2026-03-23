package config

import (
	"bytes"
	"log"
	"testing"
)

func TestBuildRejectsNonPositiveTimeout(t *testing.T) {
	_, err := NewBuilder().
		APIEndpoint(Sandbox).
		TimeoutSeconds(0).
		Build()
	if err == nil {
		t.Fatal("expected error for non-positive timeout")
	}
}

func TestBuildRejectsNegativeRetries(t *testing.T) {
	_, err := NewBuilder().
		APIEndpoint(Sandbox).
		MaxRetries(-1).
		Build()
	if err == nil {
		t.Fatal("expected error for negative retries")
	}
}

func TestBuildCarriesLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)

	cfg, err := NewBuilder().
		APIEndpoint(Sandbox).
		Logger(logger).
		Build()
	if err != nil {
		t.Fatalf("build failed: %v", err)
	}
	if cfg.Logger() != logger {
		t.Fatal("expected logger to be preserved in config")
	}
}
