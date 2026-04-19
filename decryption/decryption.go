package decryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/cheqi-io/cheqi-sdk-go/utils"
)

const (
	gcmIVLength = 12
	gcmTagSize  = 16
)

// Service provides hybrid decryption for receipts and credit notes.
type Service struct{}

// NewService creates a new decryption service.
func NewService() *Service {
	return &Service{}
}

// DecryptedReceipt contains the decrypted receipt content.
type DecryptedReceipt struct {
	ReceiptContent  string
	CustomerDetails string
	ReceiptEnvelope *models.ReceiptEnvelope
}

// DecryptedCreditNote contains the decrypted credit note content.
type DecryptedCreditNote struct {
	Content string
}

// DecryptedDeliveredCreditNote contains the decrypted delivered credit note and optional context envelope.
type DecryptedDeliveredCreditNote struct {
	CreditNoteContent       string
	CreditNoteContext       string
	CreditNoteEnvelope      *models.CreditNoteEnvelope
	CreditNoteContextEnvelope *models.CreditNoteContextEnvelope
}

// DecryptReceipt decrypts a hybrid-encrypted receipt using the client's private key.
func (s *Service) DecryptReceipt(encryptedReceipt *models.EncryptedReceipt, privateKeyBase64 string) (*DecryptedReceipt, error) {
	if encryptedReceipt == nil {
		return nil, &models.DecryptionError{Message: "encrypted receipt cannot be nil"}
	}
	if strings.TrimSpace(privateKeyBase64) == "" {
		return nil, &models.DecryptionError{Message: "private key cannot be empty"}
	}
	if strings.TrimSpace(encryptedReceipt.EncryptedReceipt) == "" {
		return nil, &models.DecryptionError{Message: "encrypted receipt content cannot be empty"}
	}
	if strings.TrimSpace(encryptedReceipt.EncryptedSymmetricKey) == "" {
		return nil, &models.DecryptionError{Message: "encrypted symmetric key cannot be empty"}
	}

	// Step 1: Decrypt the receipt AES key using RSA private key
	receiptAESKey, err := rsaDecryptKey(encryptedReceipt.EncryptedSymmetricKey, privateKeyBase64)
	if err != nil {
		return nil, &models.DecryptionError{Message: "failed to decrypt receipt AES key", Cause: err}
	}

	// Step 2: Decrypt the receipt content
	receiptContent, err := aesDecrypt(encryptedReceipt.EncryptedReceipt, receiptAESKey)
	if err != nil {
		return nil, &models.DecryptionError{Message: "failed to decrypt receipt content", Cause: err}
	}

	// Step 3: Decrypt customer details if present
	var customerDetails string
	if encryptedReceipt.EncryptedCustomerDetails != "" && encryptedReceipt.EncryptedCustomerAesKey != "" {
		customerAESKey, err := rsaDecryptKey(encryptedReceipt.EncryptedCustomerAesKey, privateKeyBase64)
		if err != nil {
			return nil, &models.DecryptionError{Message: "failed to decrypt customer AES key", Cause: err}
		}
		customerDetails, err = aesDecrypt(encryptedReceipt.EncryptedCustomerDetails, customerAESKey)
		if err != nil {
			return nil, &models.DecryptionError{Message: "failed to decrypt customer details", Cause: err}
		}
	}

	// Parse receipt envelope
	var envelope models.ReceiptEnvelope
	_ = json.Unmarshal([]byte(receiptContent), &envelope)

	return &DecryptedReceipt{
		ReceiptContent:  receiptContent,
		CustomerDetails: customerDetails,
		ReceiptEnvelope: &envelope,
	}, nil
}

// DecryptCreditNote decrypts a hybrid-encrypted credit note using the issuer's private key.
func (s *Service) DecryptCreditNote(encrypted *models.EncryptedCreditNoteInitiationRequest, privateKeyBase64 string) (*DecryptedCreditNote, error) {
	if encrypted == nil {
		return nil, &models.DecryptionError{Message: "encrypted credit note cannot be nil"}
	}
	if strings.TrimSpace(privateKeyBase64) == "" {
		return nil, &models.DecryptionError{Message: "private key cannot be empty"}
	}
	if strings.TrimSpace(models.Deref(encrypted.EncryptedSymmetricKey)) == "" {
		return nil, &models.DecryptionError{Message: "encrypted symmetric key cannot be empty"}
	}
	if strings.TrimSpace(models.Deref(encrypted.EncryptedCreditNoteInitiationRequest)) == "" {
		return nil, &models.DecryptionError{Message: "encrypted credit note content cannot be empty"}
	}

	aesKey, err := rsaDecryptKey(models.Deref(encrypted.EncryptedSymmetricKey), privateKeyBase64)
	if err != nil {
		return nil, &models.DecryptionError{Message: "failed to decrypt AES key", Cause: err}
	}

	content, err := aesDecrypt(models.Deref(encrypted.EncryptedCreditNoteInitiationRequest), aesKey)
	if err != nil {
		return nil, &models.DecryptionError{Message: "failed to decrypt credit note content", Cause: err}
	}

	return &DecryptedCreditNote{Content: content}, nil
}

// DecryptDeliveredCreditNote decrypts a delivered hybrid-encrypted credit note and optional context envelope.
func (s *Service) DecryptDeliveredCreditNote(encrypted *models.EncryptedCreditNote, privateKeyBase64 string) (*DecryptedDeliveredCreditNote, error) {
	if encrypted == nil {
		return nil, &models.DecryptionError{Message: "encrypted credit note cannot be nil"}
	}
	if strings.TrimSpace(privateKeyBase64) == "" {
		return nil, &models.DecryptionError{Message: "private key cannot be empty"}
	}
	if strings.TrimSpace(encrypted.EncryptedSymmetricKey) == "" {
		return nil, &models.DecryptionError{Message: "encrypted symmetric key cannot be empty"}
	}
	if strings.TrimSpace(encrypted.EncryptedCreditNote) == "" {
		return nil, &models.DecryptionError{Message: "encrypted credit note content cannot be empty"}
	}

	aesKey, err := rsaDecryptKey(encrypted.EncryptedSymmetricKey, privateKeyBase64)
	if err != nil {
		return nil, &models.DecryptionError{Message: "failed to decrypt AES key", Cause: err}
	}

	content, err := aesDecrypt(encrypted.EncryptedCreditNote, aesKey)
	if err != nil {
		return nil, &models.DecryptionError{Message: "failed to decrypt credit note content", Cause: err}
	}

	var envelope models.CreditNoteEnvelope
	if err := json.Unmarshal([]byte(content), &envelope); err != nil {
		return nil, &models.DecryptionError{Message: "failed to parse credit note envelope", Cause: err}
	}

	var contextContent string
	var contextEnvelope *models.CreditNoteContextEnvelope
	if strings.TrimSpace(encrypted.EncryptedCustomerDetails) != "" &&
		strings.TrimSpace(encrypted.EncryptedCustomerAesKey) != "" {
		contextAESKey, err := rsaDecryptKey(encrypted.EncryptedCustomerAesKey, privateKeyBase64)
		if err != nil {
			return nil, &models.DecryptionError{Message: "failed to decrypt customer context AES key", Cause: err}
		}

		contextContent, err = aesDecrypt(encrypted.EncryptedCustomerDetails, contextAESKey)
		if err != nil {
			return nil, &models.DecryptionError{Message: "failed to decrypt customer context", Cause: err}
		}

		var parsed models.CreditNoteContextEnvelope
		if err := json.Unmarshal([]byte(contextContent), &parsed); err != nil {
			return nil, &models.DecryptionError{Message: "failed to parse credit note context envelope", Cause: err}
		}
		contextEnvelope = &parsed
	}

	return &DecryptedDeliveredCreditNote{
		CreditNoteContent:         content,
		CreditNoteContext:         contextContent,
		CreditNoteEnvelope:        &envelope,
		CreditNoteContextEnvelope: contextEnvelope,
	}, nil
}

// aesDecrypt decrypts AES-GCM encrypted data. Input is base64(IV + ciphertext + tag).
func aesDecrypt(encryptedBase64 string, aesKey []byte) (string, error) {
	combined, err := base64.StdEncoding.DecodeString(encryptedBase64)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64: %w", err)
	}

	if len(combined) < gcmIVLength+gcmTagSize {
		return "", fmt.Errorf("encrypted data too short")
	}

	// Extract IV, ciphertext, tag
	iv := combined[:gcmIVLength]
	ciphertext := combined[gcmIVLength : len(combined)-gcmTagSize]
	tag := combined[len(combined)-gcmTagSize:]

	// Reconstruct ciphertext+tag for Go's GCM (expects tag appended)
	ciphertextWithTag := make([]byte, len(ciphertext)+len(tag))
	copy(ciphertextWithTag, ciphertext)
	copy(ciphertextWithTag[len(ciphertext):], tag)

	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", fmt.Errorf("failed to create AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	plaintext, err := gcm.Open(nil, iv, ciphertextWithTag, nil)
	if err != nil {
		return "", fmt.Errorf("AES-GCM decryption failed: %w", err)
	}

	return string(plaintext), nil
}

// rsaDecryptKey decrypts an RSA-OAEP encrypted AES key.
func rsaDecryptKey(encryptedKeyBase64, privateKeyBase64 string) ([]byte, error) {
	encryptedKey, err := base64.StdEncoding.DecodeString(encryptedKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode encrypted key: %w", err)
	}

	keyBytes, err := utils.DecodeKey(privateKeyBase64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode private key: %w", err)
	}

	privKey, err := x509.ParsePKCS8PrivateKey(keyBytes)
	if err != nil {
		// Try PKCS1 format
		privKey2, err2 := x509.ParsePKCS1PrivateKey(keyBytes)
		if err2 != nil {
			return nil, fmt.Errorf("failed to parse private key (tried PKCS8 and PKCS1): %w", err)
		}
		privKey = privKey2
	}

	rsaKey, ok := privKey.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("private key is not RSA")
	}

	// RSA-OAEP with SHA-256
	decrypted, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, rsaKey, encryptedKey, nil)
	if err != nil {
		return nil, fmt.Errorf("RSA-OAEP decryption failed: %w", err)
	}

	return decrypted, nil
}
