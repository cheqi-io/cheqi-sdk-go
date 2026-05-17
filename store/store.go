package store

import (
	"context"
	"strings"

	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
	"github.com/cheqi-io/cheqi-sdk-go/internal/sdklog"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	openapi_types "github.com/oapi-codegen/runtime/types"
)

// Service handles store/location management operations.
type Service struct {
	apiClient *httpclient.Client
}

// NewService creates a new store service.
func NewService(apiClient *httpclient.Client) *Service {
	return &Service{apiClient: apiClient}
}

// CreateStore creates a new store/location for a company.
func (s *Service) CreateStore(ctx context.Context, companyID openapi_types.UUID, request *models.CreateStoreRequest, accessToken string) (*models.StoreDTO, error) {
	if err := validateCompanyID(companyID); err != nil {
		return nil, err
	}
	if err := validateAccessToken(accessToken); err != nil {
		return nil, err
	}
	if request == nil {
		return nil, models.NewSDKError("Store request cannot be nil", models.ErrorCodeValidation, 400, nil)
	}

	sdklog.Printf(s.apiClient.Config().Logger(), "cheqi sdk: creating store")
	store, err := s.apiClient.CreateStore(ctx, companyID, request, accessToken)
	if err != nil {
		return nil, models.NewSDKError("Failed to create store: "+err.Error(), models.ErrorCodeUnknown, 0, err)
	}
	return store, nil
}

// GetStores gets all stores for a company.
func (s *Service) GetStores(ctx context.Context, companyID openapi_types.UUID, accessToken string) ([]models.StoreDTO, error) {
	if err := validateCompanyID(companyID); err != nil {
		return nil, err
	}
	if err := validateAccessToken(accessToken); err != nil {
		return nil, err
	}

	return s.apiClient.GetStores(ctx, companyID, nil, accessToken)
}

// GetActiveStores gets active stores for a company.
func (s *Service) GetActiveStores(ctx context.Context, companyID openapi_types.UUID, accessToken string) ([]models.StoreDTO, error) {
	if err := validateCompanyID(companyID); err != nil {
		return nil, err
	}
	if err := validateAccessToken(accessToken); err != nil {
		return nil, err
	}

	active := true
	return s.apiClient.GetStores(ctx, companyID, &active, accessToken)
}

// GetStore gets a specific store by ID.
func (s *Service) GetStore(ctx context.Context, companyID, storeID openapi_types.UUID, accessToken string) (*models.StoreDTO, error) {
	if err := validateCompanyID(companyID); err != nil {
		return nil, err
	}
	if err := validateStoreID(storeID); err != nil {
		return nil, err
	}
	if err := validateAccessToken(accessToken); err != nil {
		return nil, err
	}

	return s.apiClient.GetStore(ctx, companyID, storeID, accessToken)
}

// UpdateStore updates a store.
func (s *Service) UpdateStore(ctx context.Context, companyID, storeID openapi_types.UUID, request *models.UpdateStoreRequest, accessToken string) (*models.StoreDTO, error) {
	if err := validateCompanyID(companyID); err != nil {
		return nil, err
	}
	if err := validateStoreID(storeID); err != nil {
		return nil, err
	}
	if err := validateAccessToken(accessToken); err != nil {
		return nil, err
	}
	if request == nil {
		return nil, models.NewSDKError("Store request cannot be nil", models.ErrorCodeValidation, 400, nil)
	}

	store, err := s.apiClient.UpdateStore(ctx, companyID, storeID, request, accessToken)
	if err != nil {
		return nil, models.NewSDKError("Failed to update store: "+err.Error(), models.ErrorCodeUnknown, 0, err)
	}
	return store, nil
}

// DeleteStore deletes a store.
func (s *Service) DeleteStore(ctx context.Context, companyID, storeID openapi_types.UUID, accessToken string) error {
	if err := validateCompanyID(companyID); err != nil {
		return err
	}
	if err := validateStoreID(storeID); err != nil {
		return err
	}
	if err := validateAccessToken(accessToken); err != nil {
		return err
	}

	if err := s.apiClient.DeleteStore(ctx, companyID, storeID, accessToken); err != nil {
		return models.NewSDKError("Failed to delete store: "+err.Error(), models.ErrorCodeUnknown, 0, err)
	}
	return nil
}

// ActivateStore activates a store.
func (s *Service) ActivateStore(ctx context.Context, companyID, storeID openapi_types.UUID, accessToken string) error {
	if err := validateCompanyID(companyID); err != nil {
		return err
	}
	if err := validateStoreID(storeID); err != nil {
		return err
	}
	if err := validateAccessToken(accessToken); err != nil {
		return err
	}

	if err := s.apiClient.ActivateStore(ctx, companyID, storeID, accessToken); err != nil {
		return models.NewSDKError("Failed to activate store: "+err.Error(), models.ErrorCodeUnknown, 0, err)
	}
	return nil
}

// DeactivateStore deactivates a store.
func (s *Service) DeactivateStore(ctx context.Context, companyID, storeID openapi_types.UUID, accessToken string) error {
	if err := validateCompanyID(companyID); err != nil {
		return err
	}
	if err := validateStoreID(storeID); err != nil {
		return err
	}
	if err := validateAccessToken(accessToken); err != nil {
		return err
	}

	if err := s.apiClient.DeactivateStore(ctx, companyID, storeID, accessToken); err != nil {
		return models.NewSDKError("Failed to deactivate store: "+err.Error(), models.ErrorCodeUnknown, 0, err)
	}
	return nil
}

func validateCompanyID(companyID openapi_types.UUID) error {
	var zero openapi_types.UUID
	if companyID == zero {
		return models.NewSDKError("Company ID cannot be empty", models.ErrorCodeValidation, 400, nil)
	}
	return nil
}

func validateStoreID(storeID openapi_types.UUID) error {
	var zero openapi_types.UUID
	if storeID == zero {
		return models.NewSDKError("Store ID cannot be empty", models.ErrorCodeValidation, 400, nil)
	}
	return nil
}

func validateAccessToken(accessToken string) error {
	if strings.TrimSpace(accessToken) == "" {
		return models.NewSDKError("Access token cannot be empty", models.ErrorCodeAuthFailed, 401, nil)
	}
	return nil
}
