package company

import (
	"context"
	"log"

	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/models"
)

// CompanyService handles company provisioning.
type CompanyService struct {
	apiClient *httpclient.Client
}

// NewCompanyService creates a new company service.
func NewCompanyService(apiClient *httpclient.Client) *CompanyService {
	return &CompanyService{apiClient: apiClient}
}

// ProvisionCompany provisions a new company.
func (s *CompanyService) ProvisionCompany(ctx context.Context, request *models.ProvisionCompanyRequest) (*models.ProvisionCompanyResponse, error) {
	if request == nil || request.Company == nil {
		return nil, models.NewSDKError("Company request cannot be null", models.ErrorCodeValidation, 400, nil)
	}
	log.Printf("[INFO] Provisioning company name=%s", request.Company.CompanyName)
	return s.apiClient.ProvisionCompany(ctx, request)
}

// StoreService handles store/location management.
type StoreService struct {
	apiClient *httpclient.Client
}

// NewStoreService creates a new store service.
func NewStoreService(apiClient *httpclient.Client) *StoreService {
	return &StoreService{apiClient: apiClient}
}

// CreateStore creates a new store for a company.
func (s *StoreService) CreateStore(ctx context.Context, companyID string, request *models.CreateStoreRequest, accessToken string) (*models.Store, error) {
	log.Printf("[INFO] Creating store companyId=%s", companyID)
	return s.apiClient.CreateStore(ctx, companyID, request, accessToken)
}

// GetStores retrieves stores for a company.
func (s *StoreService) GetStores(ctx context.Context, companyID string, activeOnly bool, accessToken string) ([]models.Store, error) {
	return s.apiClient.GetStores(ctx, companyID, activeOnly, accessToken)
}

// GetStore retrieves a single store.
func (s *StoreService) GetStore(ctx context.Context, companyID, storeID, accessToken string) (*models.Store, error) {
	return s.apiClient.GetStore(ctx, companyID, storeID, accessToken)
}

// UpdateStore updates a store.
func (s *StoreService) UpdateStore(ctx context.Context, companyID, storeID string, request *models.CreateStoreRequest, accessToken string) (*models.Store, error) {
	log.Printf("[INFO] Updating store companyId=%s storeId=%s", companyID, storeID)
	return s.apiClient.UpdateStore(ctx, companyID, storeID, request, accessToken)
}

// DeleteStore deletes a store.
func (s *StoreService) DeleteStore(ctx context.Context, companyID, storeID, accessToken string) error {
	log.Printf("[INFO] Deleting store companyId=%s storeId=%s", companyID, storeID)
	return s.apiClient.DeleteStore(ctx, companyID, storeID, accessToken)
}

// ActivateStore activates a store.
func (s *StoreService) ActivateStore(ctx context.Context, companyID, storeID, accessToken string) error {
	log.Printf("[INFO] Activating store companyId=%s storeId=%s", companyID, storeID)
	return s.apiClient.ActivateStore(ctx, companyID, storeID, accessToken)
}

// DeactivateStore deactivates a store.
func (s *StoreService) DeactivateStore(ctx context.Context, companyID, storeID, accessToken string) error {
	log.Printf("[INFO] Deactivating store companyId=%s storeId=%s", companyID, storeID)
	return s.apiClient.DeactivateStore(ctx, companyID, storeID, accessToken)
}
