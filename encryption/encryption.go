package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"math/big"
	"strings"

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
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create AES cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	iv := make([]byte, gcmIVLength)
	if _, err := rand.Read(iv); err != nil {
		return "", fmt.Errorf("failed to generate IV: %w", err)
	}

	ciphertextWithTag := gcm.Seal(nil, iv, plaintext, nil)

	ciphertext := ciphertextWithTag[:len(ciphertextWithTag)-gcmTagSize]
	tag := ciphertextWithTag[len(ciphertextWithTag)-gcmTagSize:]

	combined := make([]byte, 0, len(iv)+len(ciphertext)+len(tag))
	combined = append(combined, iv...)
	combined = append(combined, ciphertext...)
	combined = append(combined, tag...)

	return base64.StdEncoding.EncodeToString(combined), nil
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

	rsaPub, err := parseRawRSAPublicKey(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse RSA public key in any format: %w", err)
	}
	return rsaPub, nil
}

func parseRawRSAPublicKey(data []byte) (*rsa.PublicKey, error) {
	offset := 0
	if len(data) < 2 || data[offset] != 0x30 {
		return nil, fmt.Errorf("invalid ASN.1 SEQUENCE tag")
	}
	offset++
	offset += asn1LengthBytes(data, offset)

	modulus, newOffset, err := parseASN1Integer(data, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to parse modulus: %w", err)
	}
	offset = newOffset

	exponent, _, err := parseASN1Integer(data, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to parse exponent: %w", err)
	}

	if !exponent.IsInt64() {
		return nil, fmt.Errorf("exponent too large")
	}

	return &rsa.PublicKey{
		N: modulus,
		E: int(exponent.Int64()),
	}, nil
}

func parseASN1Integer(data []byte, offset int) (*big.Int, int, error) {
	if offset >= len(data) || data[offset] != 0x02 {
		return nil, 0, fmt.Errorf("invalid ASN.1 INTEGER tag at offset %d", offset)
	}
	offset++

	length, lengthBytes := asn1Length(data, offset)
	offset += lengthBytes

	if offset+length > len(data) {
		return nil, 0, fmt.Errorf("ASN.1 INTEGER extends beyond data")
	}

	intBytes := data[offset : offset+length]
	n := new(big.Int).SetBytes(intBytes)

	return n, offset + length, nil
}

func asn1Length(data []byte, offset int) (int, int) {
	if offset >= len(data) {
		return 0, 1
	}
	firstByte := data[offset]
	if firstByte&0x80 == 0 {
		return int(firstByte), 1
	}
	numBytes := int(firstByte & 0x7F)
	length := 0
	for i := 0; i < numBytes && offset+1+i < len(data); i++ {
		length = (length << 8) | int(data[offset+1+i])
	}
	return length, 1 + numBytes
}

func asn1LengthBytes(data []byte, offset int) int {
	_, bytes := asn1Length(data, offset)
	return bytes
}
