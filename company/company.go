package company

import (
	"context"

	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/google/uuid"
)

// Service handles company operations.
type Service struct {
	apiClient *httpclient.Client
}

// NewService creates a new company service.
func NewService(apiClient *httpclient.Client) *Service {
	return &Service{apiClient: apiClient}
}

func (s *Service) InviteUsers(ctx context.Context, id uuid.UUID, emails []string, resend *bool) (*models.InviteEmployeesResponse, error) {
	return s.apiClient.InviteUsers(ctx, id, emails, resend)
}

func (s *Service) ListReceiptDestinations(ctx context.Context) ([]models.DestinationResponse, error) {
	return s.apiClient.ListReceiptDestinations(ctx)
}

func (s *Service) RegisterReceiptDestination(ctx context.Context, r *models.RegisterRequest) (*models.RegisterResponse, error) {
	return s.apiClient.RegisterReceiptDestination(ctx, r)
}

func (s *Service) GetPendingReceipts(ctx context.Context, id uuid.UUID) ([]models.WebhookReceiptEnvelope, error) {
	return s.apiClient.GetPendingReceipts(ctx, id)
}

func (s *Service) AcknowledgeReceipts(ctx context.Context, id uuid.UUID, receipts []string) error {
	return s.apiClient.AcknowledgeReceipts(ctx, id, receipts)
}

func (s *Service) DeactivateReceiptDestination(ctx context.Context, id uuid.UUID) error {
	return s.apiClient.DeactivateReceiptDestination(ctx, id)
}
