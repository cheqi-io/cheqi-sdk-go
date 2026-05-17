package company

import (
	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
)

// Service handles company operations.
type Service struct {
	apiClient *httpclient.Client
}

// NewService creates a new company service.
func NewService(apiClient *httpclient.Client) *Service {
	return &Service{apiClient: apiClient}
}
