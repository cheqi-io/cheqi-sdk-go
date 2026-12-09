package encryption

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/cheqi-io/cheqi-sdk-go/internal/cryptoutil"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/cheqi-io/cheqi-sdk-go/utils"
)

const (
	aesKeySize  = 32 // AES-256
	gcmIVLength = 12
	gcmTagSize  = 16
)

// Service provides hybrid encryption (AES-256-GCM + RSA-OAEP).
type Service struct{}

// NewService creates a new encryption service.
func NewService() *Service {
	return &Service{}
}

// EncryptReceiptForRecipient encrypts a receipt for a single recipient using hybrid encryption.
func (s *Service) EncryptReceiptForRecipient(purchaseReceipt string, recipient *models.MatchedRecipient) (*models.EncryptedReceiptRequest, error) {
	if strings.TrimSpace(purchaseReceipt) == "" {
		return nil, &models.EncryptionError{Message: "purchase receipt cannot be empty"}
	}
	if recipient == nil {
		return nil, &models.EncryptionError{Message: "recipient cannot be nil"}
	}
	if strings.TrimSpace(models.Deref(recipient.Id)) == "" {
		return nil, &models.EncryptionError{Message: "recipient ID cannot be empty"}
	}
	if strings.TrimSpace(models.Deref(recipient.PublicKey)) == "" {
		return nil, &models.EncryptionError{Message: "recipient public key cannot be empty"}
	}

	aesKey, err := generateAESKey()
	if err != nil {
		return nil, &models.EncryptionError{Message: "failed to generate AES key", Cause: err}
	}

	encryptedData, err := aesEncrypt([]byte(purchaseReceipt), aesKey)
	if err != nil {
		return nil, &models.EncryptionError{Message: "AES encryption failed", Cause: err}
	}

	encryptedKey, err := rsaEncryptKey(aesKey, models.Deref(recipient.PublicKey))
	if err != nil {
		return nil, &models.EncryptionError{Message: "RSA key encryption failed", Cause: err}
	}

	return &models.EncryptedReceiptRequest{
		RecipientId:           models.Deref(recipient.Id),
		PublicKey:             models.Deref(recipient.PublicKey),
		EncryptedReceipt:      encryptedData,
		EncryptedSymmetricKey: encryptedKey,
	}, nil
}

// EncryptCreditNoteForRecipient encrypts a credit note for a single recipient.
func (s *Service) EncryptCreditNoteForRecipient(creditNote string, recipient *models.MatchedRecipient) (*models.EncryptedCreditNote, error) {
	if strings.TrimSpace(creditNote) == "" {
		return nil, &models.EncryptionError{Message: "credit note cannot be empty"}
	}
	if recipient == nil {
		return nil, &models.EncryptionError{Message: "recipient cannot be nil"}
	}
	if strings.TrimSpace(models.Deref(recipient.Id)) == "" {
		return nil, &models.EncryptionError{Message: "recipient ID cannot be empty"}
	}
	if strings.TrimSpace(models.Deref(recipient.PublicKey)) == "" {
		return nil, &models.EncryptionError{Message: "recipient public key cannot be empty"}
	}

	aesKey, err := generateAESKey()
	if err != nil {
		return nil, &models.EncryptionError{Message: "failed to generate AES key", Cause: err}
	}

	encryptedData, err := aesEncrypt([]byte(creditNote), aesKey)
	if err != nil {
		return nil, &models.EncryptionError{Message: "AES encryption failed", Cause: err}
	}

	encryptedKey, err := rsaEncryptKey(aesKey, models.Deref(recipient.PublicKey))
	if err != nil {
		return nil, &models.EncryptionError{Message: "RSA key encryption failed", Cause: err}
	}

	return &models.EncryptedCreditNote{
		RecipientId:           recipient.Id,
		PublicKey:             models.Deref(recipient.PublicKey),
		EncryptedCreditNote:   encryptedData,
		EncryptedSymmetricKey: encryptedKey,
	}, nil
}

// generateAESKey generates a random AES-256 key.
func generateAESKey() ([]byte, error) {
	key := make([]byte, aesKeySize)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("failed to generate random key: %w", err)
	}
	return key, nil
}

// aesEncrypt encrypts plaintext with AES-256-GCM and returns base64(IV + ciphertext + tag).
func aesEncrypt(plaintext, key []byte) (string, error) {
	return cryptoutil.Encrypt(plaintext, key)
}

// rsaEncryptKey encrypts an AES key with RSA-OAEP using the recipient's public key.
func rsaEncryptKey(aesKey []byte, publicKeyBase64 string) (string, error) {
	pubKey, err := parseRSAPublicKey(publicKeyBase64)
	if err != nil {
		return "", fmt.Errorf("failed to parse public key: %w", err)
	}

	encrypted, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pubKey, aesKey, nil)
	if err != nil {
		return "", fmt.Errorf("RSA-OAEP encryption failed: %w", err)
	}

	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// parseRSAPublicKey parses a base64-encoded RSA public key.
func parseRSAPublicKey(publicKeyBase64 string) (*rsa.PublicKey, error) {
	keyBytes, err := utils.DecodeKey(publicKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode public key: %w", err)
	}

	pubInterface, err := x509.ParsePKIXPublicKey(keyBytes)
	if err == nil {
		if rsaPub, ok := pubInterface.(*rsa.PublicKey); ok {
			return rsaPub, nil
		}
		return nil, fmt.Errorf("parsed key is not RSA")
	}

	rsaPub, err := x509.ParsePKCS1PublicKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse RSA public key in any format: %w", err)
	}
	return rsaPub, nil
}

// EncryptForDevice encrypts a definitive payload for one temporary device recipient.
func (s *Service) EncryptForDevice(payload string, recipient *models.MatchedRecipient) (*models.EncryptedReceiptPayload, error) {
	encrypted, err := s.EncryptReceiptForRecipient(payload, recipient)
	if err != nil {
		return nil, err
	}
	return &models.EncryptedReceiptPayload{DeviceRecipientId: encrypted.RecipientId, EncryptedContent: encrypted.EncryptedReceipt, EncryptedAesKey: encrypted.EncryptedSymmetricKey}, nil
}

// EncryptForDevices uses a fresh symmetric key and nonce for each recipient.
func (s *Service) EncryptForDevices(payload string, recipients []models.MatchedRecipient) ([]models.EncryptedReceiptPayload, error) {
	if len(recipients) == 0 {
		return nil, models.NewSDKError("match must contain owner devices", models.ErrorCodeValidation, 400, nil)
	}
	deliveries := make([]models.EncryptedReceiptPayload, 0, len(recipients))
	for i := range recipients {
		d, err := s.EncryptForDevice(payload, &recipients[i])
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, *d)
	}
	return deliveries, nil
}
