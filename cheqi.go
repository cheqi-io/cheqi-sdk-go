// Package cheqi provides the Cheqi SDK for Go, enabling end-to-end encrypted
// digital receipt processing.
package cheqi

import (
	"context"
	"log"
	"net/http"

	"github.com/cheqi-io/cheqi-sdk-go/company"
	"github.com/cheqi-io/cheqi-sdk-go/config"
	"github.com/cheqi-io/cheqi-sdk-go/creditnote"
	"github.com/cheqi-io/cheqi-sdk-go/decryption"
	"github.com/cheqi-io/cheqi-sdk-go/download"
	"github.com/cheqi-io/cheqi-sdk-go/encryption"
	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/invoice"
	"github.com/cheqi-io/cheqi-sdk-go/matching"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/cheqi-io/cheqi-sdk-go/oauth"
	"github.com/cheqi-io/cheqi-sdk-go/receipt"
	"github.com/cheqi-io/cheqi-sdk-go/store"
	"github.com/cheqi-io/cheqi-sdk-go/verification"
	"github.com/cheqi-io/cheqi-sdk-go/webhook"
)

const (
	Test       = config.Test
	Sandbox    = config.Sandbox
	Production = config.Production
)

// SDK is the main entry point for the Cheqi SDK.
type SDK struct {
	config              *config.Config
	encryptionService   *encryption.Service
	decryptionService   *decryption.Service
	apiClient           *httpclient.Client
	matchingService     *matching.Service
	receiptService      *receipt.Service
	companyService      *company.Service
	storeService        *store.Service
	verificationService *verification.Service
	creditNoteService   *creditnote.Service
}

// Option configures the SDK.
type Option func(*config.Builder)

func WithEnvironment(env config.Environment) Option {
	return func(b *config.Builder) { b.APIEndpoint(env) }
}

func WithCustomEndpoint(url string) Option {
	return func(b *config.Builder) { b.CustomAPIEndpoint(url) }
}

func WithAPIKey(apiKey string) Option {
	return func(b *config.Builder) { b.APIKey(apiKey) }
}

func WithPrivateKey(privateKeyBase64 string) Option {
	return func(b *config.Builder) { b.PrivateKey(privateKeyBase64) }
}

func WithTimeout(seconds int) Option {
	return func(b *config.Builder) { b.TimeoutSeconds(seconds) }
}

func WithMaxRetries(maxRetries int) Option {
	return func(b *config.Builder) { b.MaxRetries(maxRetries) }
}

func WithLogger(logger *log.Logger) Option {
	return func(b *config.Builder) { b.Logger(logger) }
}

// NewSDK creates a new Cheqi SDK instance with the given options.
func NewSDK(opts ...Option) (*SDK, error) {
	builder := config.NewBuilder()
	for _, opt := range opts {
		opt(builder)
	}

	cfg, err := builder.Build()
	if err != nil {
		return nil, err
	}

	encSvc := encryption.NewService()
	decSvc := decryption.NewService()
	apiClient := httpclient.NewClient(cfg)
	matchSvc := matching.NewService(apiClient)
	receiptSvc := receipt.NewService(apiClient, encSvc, matchSvc)
	companySvc := company.NewService(apiClient)
	storeSvc := store.NewService(apiClient)
	verifySvc := verification.NewService()
	creditNoteSvc := creditnote.NewService(apiClient, encSvc, matchSvc)

	return &SDK{
		config:              cfg,
		encryptionService:   encSvc,
		decryptionService:   decSvc,
		apiClient:           apiClient,
		matchingService:     matchSvc,
		receiptService:      receiptSvc,
		companyService:      companySvc,
		storeService:        storeSvc,
		verificationService: verifySvc,
		creditNoteService:   creditNoteSvc,
	}, nil
}

func (s *SDK) EncryptionService() *encryption.Service     { return s.encryptionService }
func (s *SDK) DecryptionService() *decryption.Service     { return s.decryptionService }
func (s *SDK) MatchingService() *matching.Service         { return s.matchingService }
func (s *SDK) ReceiptService() *receipt.Service           { return s.receiptService }
func (s *SDK) CompanyService() *company.Service           { return s.companyService }
func (s *SDK) StoreService() *store.Service               { return s.storeService }
func (s *SDK) VerificationService() *verification.Service { return s.verificationService }
func (s *SDK) CreditNoteService() *creditnote.Service     { return s.creditNoteService }
func (s *SDK) APIClient() *httpclient.Client              { return s.apiClient }
func (s *SDK) Config() *config.Config                     { return s.config }

func (s *SDK) ProcessEncryptedCreditNote(encrypted *models.EncryptedCreditNote, privateKeyBase64 string) (*decryption.DecryptedDeliveredCreditNote, error) {
	return s.creditNoteService.DecryptDeliveredCreditNote(encrypted, privateKeyBase64)
}

type RequestOptions = httpclient.RequestOptions

func WithRequestOptions(ctx context.Context, opts RequestOptions) context.Context {
	return httpclient.WithRequestOptions(ctx, opts)
}
func WithReceiptDownloadBaseURL(url string) Option {
	return func(b *config.Builder) { b.ReceiptDownloadBaseURL(url) }
}
func WithHTTPClient(client *http.Client) Option {
	return func(b *config.Builder) { b.HTTPClient(client) }
}
func (s *SDK) DownloadService() *download.Service { return &download.Service{} }
func (s *SDK) OAuthService() *oauth.Service       { return oauth.NewService(s.apiClient) }
func (s *SDK) InvoiceService() *invoice.Service   { return invoice.NewService(s.apiClient) }
func (s *SDK) WebhookService() *webhook.Service   { return webhook.NewService(s.apiClient) }
