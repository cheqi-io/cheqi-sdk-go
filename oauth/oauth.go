package oauth

import (
	"context"
	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/models"
)

type Service struct{ client *httpclient.Client }

func NewService(c *httpclient.Client) *Service { return &Service{c} }
func (s *Service) RequestAccessToken(ctx context.Context, r *models.ClientCredentialsTokenRequest) (*models.OAuthTokenExchangeResponse, error) {
	return s.client.RequestAccessToken(ctx, r)
}
