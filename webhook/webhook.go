package webhook

import (
	"context"
	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/google/uuid"
)

type Service struct{ client *httpclient.Client }

func NewService(c *httpclient.Client) *Service { return &Service{c} }
func (s *Service) UpdateSubscriptionURL(ctx context.Context, id uuid.UUID, notificationURL string) (*models.WebhookDTO, error) {
	return s.client.UpdateWebhookSubscriptionURL(ctx, id, notificationURL)
}
