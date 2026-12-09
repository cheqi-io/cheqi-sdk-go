package models

import "fmt"

// Error codes for SDK exceptions.
const (
	ErrorCodeValidation       = "VALIDATION_ERROR"
	ErrorCodeAuthFailed       = "AUTHENTICATION_FAILED"
	ErrorCodeCustomerNotFound = "CUSTOMER_NOT_FOUND"
	ErrorCodeEncryptionFailed = "ENCRYPTION_FAILED"
	ErrorCodeDecryptionFailed = "DECRYPTION_FAILED"
	ErrorCodeNetworkError     = "NETWORK_ERROR"
	ErrorCodeInvalidRequest   = "INVALID_REQUEST"
	ErrorCodeUnknown          = "UNKNOWN_ERROR"
)

// SDKError is the base error type for the Cheqi SDK.
type SDKError struct {
	ValidationReport *InvoiceValidationReport
	Message          string
	ErrorCode        string
	HTTPStatus       int
	CorrelationID    string
	Cause            error
}

func (e *SDKError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("cheqi: %s: %v", e.Message, e.Cause)
	}
	return fmt.Sprintf("cheqi: %s", e.Message)
}

func (e *SDKError) Unwrap() error {
	return e.Cause
}

// NewSDKError creates a new SDKError.
func NewSDKError(message, errorCode string, httpStatus int, cause error) *SDKError {
	return &SDKError{
		Message:    message,
		ErrorCode:  errorCode,
		HTTPStatus: httpStatus,
		Cause:      cause,
	}
}

// APIError represents an HTTP API error.
type APIError struct {
	RetryAfterSeconds *int32
	Message           string
	ErrorCode         string
	HTTPStatus        int
	CorrelationID     string
	Retryable         bool
	Cause             error
}

func (e *APIError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("cheqi api: [%d] %s: %v", e.HTTPStatus, e.Message, e.Cause)
	}
	return fmt.Sprintf("cheqi api: [%d] %s", e.HTTPStatus, e.Message)
}

func (e *APIError) Unwrap() error {
	return e.Cause
}

// NewAPIError creates a new APIError.
func NewAPIError(message string, httpStatus int, errorCode string, cause error) *APIError {
	return &APIError{
		Message:    message,
		ErrorCode:  errorCode,
		HTTPStatus: httpStatus,
		Retryable:  httpStatus == 408 || httpStatus == 429 || httpStatus >= 500,
		Cause:      cause,
	}
}

// EncryptionError represents an encryption failure.
type EncryptionError struct {
	Message string
	Cause   error
}

func (e *EncryptionError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("cheqi encryption: %s: %v", e.Message, e.Cause)
	}
	return fmt.Sprintf("cheqi encryption: %s", e.Message)
}

func (e *EncryptionError) Unwrap() error { return e.Cause }

// DecryptionError represents a decryption failure.
type DecryptionError struct {
	Message string
	Cause   error
}

func (e *DecryptionError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("cheqi decryption: %s: %v", e.Message, e.Cause)
	}
	return fmt.Sprintf("cheqi decryption: %s", e.Message)
}

func (e *DecryptionError) Unwrap() error { return e.Cause }
