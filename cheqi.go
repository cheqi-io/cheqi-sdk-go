// Package cheqi provides the Cheqi SDK for Go, enabling end-to-end encrypted
// digital receipt processing.
//
// The SDK enables suppliers to:
//   - Match customers using payment identifiers
//   - Generate receipt templates from transaction data
//   - Create encrypted receipts for matched customers
//   - Communicate with Cheqi backend through encrypted channels
//
// Example usage:
//
//	sdk, err := cheqi.NewSDK(
//	    cheqi.WithEnvironment(cheqi.Production),
//	    cheqi.WithAPIKey("sk_live_..."),
//	)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	result, err := sdk.ReceiptService().ProcessCompleteReceipt(ctx, identificationDetails, receiptRequest)
package cheqi

import (
	"github.com/cheqi-io/cheqi-sdk-go/config"
	"github.com/cheqi-io/cheqi-sdk-go/company"
	"github.com/cheqi-io/cheqi-sdk-go/creditnote"
	"github.com/cheqi-io/cheqi-sdk-go/decryption"
	"github.com/cheqi-io/cheqi-sdk-go/encryption"
	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/matching"
	"github.com/cheqi-io/cheqi-sdk-go/receipt"
	"github.com/cheqi-io/cheqi-sdk-go/verification"
)

// Re-export environment constants for convenience.
const (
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
	verificationService *verification.Service
	creditNoteService   *creditnote.Service
	companyService      *company.CompanyService
	storeService        *company.StoreService
}

// Option configures the SDK.
type Option func(*config.Builder)

// WithEnvironment sets the API endpoint using a predefined environment.
func WithEnvironment(env config.Environment) Option {
	return func(b *config.Builder) {
		b.APIEndpoint(env)
	}
}

// WithCustomEndpoint sets a custom API endpoint URL.
func WithCustomEndpoint(url string) Option {
	return func(b *config.Builder) {
		b.CustomAPIEndpoint(url)
	}
}

// WithAPIKey sets the API key for direct company access.
func WithAPIKey(apiKey string) Option {
	return func(b *config.Builder) {
		b.APIKey(apiKey)
	}
}

// WithPrivateKey sets the issuer's private key for decrypting credit note requests.
func WithPrivateKey(privateKeyBase64 string) Option {
	return func(b *config.Builder) {
		b.PrivateKey(privateKeyBase64)
	}
}

// WithTimeout sets the HTTP timeout in seconds.
func WithTimeout(seconds int) Option {
	return func(b *config.Builder) {
		b.TimeoutSeconds(seconds)
	}
}

// WithMaxRetries sets the maximum number of retry attempts.
func WithMaxRetries(maxRetries int) Option {
	return func(b *config.Builder) {
		b.MaxRetries(maxRetries)
	}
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
	verifySvc := verification.NewService()
	creditNoteSvc := creditnote.NewService(apiClient, encSvc, matchSvc)
	companySvc := company.NewCompanyService(apiClient)
	storeSvc := company.NewStoreService(apiClient)

	return &SDK{
		config:              cfg,
		encryptionService:   encSvc,
		decryptionService:   decSvc,
		apiClient:           apiClient,
		matchingService:     matchSvc,
		receiptService:      receiptSvc,
		verificationService: verifySvc,
		creditNoteService:   creditNoteSvc,
		companyService:      companySvc,
		storeService:        storeSvc,
	}, nil
}

// EncryptionService returns the encryption service for advanced operations.
func (s *SDK) EncryptionService() *encryption.Service { return s.encryptionService }

// DecryptionService returns the decryption service for advanced operations.
func (s *SDK) DecryptionService() *decryption.Service { return s.decryptionService }

// MatchingService returns the matching service for customer identification.
func (s *SDK) MatchingService() *matching.Service { return s.matchingService }

// ReceiptService returns the receipt service for receipt template generation and encryption.
func (s *SDK) ReceiptService() *receipt.Service { return s.receiptService }

// VerificationService returns the verification service for receipt integrity verification.
func (s *SDK) VerificationService() *verification.Service { return s.verificationService }

// CreditNoteService returns the credit note service for credit note processing.
func (s *SDK) CreditNoteService() *creditnote.Service { return s.creditNoteService }

// CompanyService returns the company service for company provisioning.
func (s *SDK) CompanyService() *company.CompanyService { return s.companyService }

// StoreService returns the store service for store management.
func (s *SDK) StoreService() *company.StoreService { return s.storeService }

// APIClient returns the API client for direct backend communication.
func (s *SDK) APIClient() *httpclient.Client { return s.apiClient }

// Config returns the current SDK configuration.
func (s *SDK) Config() *config.Config { return s.config }
