package models

import "time"

// CompanyAddress represents a company's address.
type CompanyAddress struct {
	Street     string `json:"street,omitempty"`
	City       string `json:"city,omitempty"`
	PostalCode string `json:"postalCode,omitempty"`
	Country    string `json:"country,omitempty"`
	State      string `json:"state,omitempty"`
}

// Company represents a company in Cheqi.
type Company struct {
	CompanyName    string          `json:"companyName,omitempty"`
	VATNumber      string          `json:"vatNumber,omitempty"`
	Address        *CompanyAddress `json:"address,omitempty"`
	ContactEmail   string          `json:"contactEmail,omitempty"`
	ContactPhone   string          `json:"contactPhone,omitempty"`
}

// ProvisionCompanyRequest is the request to provision a company.
type ProvisionCompanyRequest struct {
	Company *Company `json:"company"`
}

// ProvisionCompanyResponse is the response from company provisioning.
type ProvisionCompanyResponse struct {
	CompanyID string `json:"companyId,omitempty"`
	APIKey    string `json:"apiKey,omitempty"`
}

// Store represents a store/location.
type Store struct {
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Address   *CompanyAddress `json:"address,omitempty"`
	Active    bool            `json:"active"`
	CreatedAt *time.Time      `json:"createdAt,omitempty"`
}

// CreateStoreRequest is the request to create a store.
type CreateStoreRequest struct {
	Name    string          `json:"name,omitempty"`
	Address *CompanyAddress `json:"address,omitempty"`
}
