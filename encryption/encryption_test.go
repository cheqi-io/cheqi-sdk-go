package encryption

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"testing"

	"github.com/cheqi-io/cheqi-sdk-go/models"
)

func generateTestKeyPair(t *testing.T) (privateB64, publicB64 string) {
	t.Helper()
	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}

	privBytes, err := x509.MarshalPKCS8PrivateKey(privKey)
	if err != nil {
		t.Fatalf("failed to marshal private key: %v", err)
	}

	pubBytes, err := x509.MarshalPKIXPublicKey(&privKey.PublicKey)
	if err != nil {
		t.Fatalf("failed to marshal public key: %v", err)
	}

	return base64.StdEncoding.EncodeToString(privBytes), base64.StdEncoding.EncodeToString(pubBytes)
}

func TestEncryptReceiptForRecipient(t *testing.T) {
	_, pubB64 := generateTestKeyPair(t)
	svc := NewService()

	recipientID := "rcpt_test123"
	recipient := &models.MatchedRecipient{
		Id:        &recipientID,
		PublicKey: &pubB64,
	}

	result, err := svc.EncryptReceiptForRecipient(`{"cheqiReceipt":{"test":"data"}}`, recipient)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	if result.EncryptedReceipt == nil || *result.EncryptedReceipt == "" {
		t.Error("encrypted receipt should not be empty")
	}
	if result.EncryptedSymmetricKey == nil || *result.EncryptedSymmetricKey == "" {
		t.Error("encrypted symmetric key should not be empty")
	}
	if *result.RecipientId != recipientID {
		t.Errorf("recipientId = %s, want %s", *result.RecipientId, recipientID)
	}
	if *result.PublicKey != pubB64 {
		t.Error("public key should match recipient")
	}
}

func TestEncryptReceiptForRecipient_EmptyReceipt(t *testing.T) {
	_, pubB64 := generateTestKeyPair(t)
	svc := NewService()

	recipient := &models.MatchedRecipient{PublicKey: &pubB64}
	_, err := svc.EncryptReceiptForRecipient("", recipient)
	if err == nil {
		t.Error("expected error for empty receipt")
	}
}

func TestEncryptReceiptForRecipient_NilRecipient(t *testing.T) {
	svc := NewService()
	_, err := svc.EncryptReceiptForRecipient("test", nil)
	if err == nil {
		t.Error("expected error for nil recipient")
	}
}

func TestEncryptCreditNoteForRecipient(t *testing.T) {
	_, pubB64 := generateTestKeyPair(t)
	svc := NewService()

	recipientID := "rcpt_cn_test"
	recipient := &models.MatchedRecipient{
		Id:        &recipientID,
		PublicKey: &pubB64,
	}

	result, err := svc.EncryptCreditNoteForRecipient(`{"creditNote":"data"}`, recipient)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	if result.EncryptedCreditNote == "" {
		t.Error("encrypted credit note should not be empty")
	}
	if result.EncryptedSymmetricKey == "" {
		t.Error("encrypted symmetric key should not be empty")
	}
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	privB64, pubB64 := generateTestKeyPair(t)
	svc := NewService()

	plaintext := `{"cheqiReceipt":{"products":[{"name":"Coffee","price":5.00}]}}`

	recipientID := "rcpt_roundtrip"
	recipient := &models.MatchedRecipient{
		Id:        &recipientID,
		PublicKey: &pubB64,
	}

	encrypted, err := svc.EncryptReceiptForRecipient(plaintext, recipient)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	// Decrypt the AES key with RSA
	encKeyBytes, _ := base64.StdEncoding.DecodeString(*encrypted.EncryptedSymmetricKey)
	privKeyBytes, _ := base64.StdEncoding.DecodeString(privB64)
	privKey, _ := x509.ParsePKCS8PrivateKey(privKeyBytes)
	rsaPriv := privKey.(*rsa.PrivateKey)

	aesKey, err := rsa.DecryptOAEP(
		newSHA256(),
		rand.Reader,
		rsaPriv,
		encKeyBytes,
		nil,
	)
	if err != nil {
		t.Fatalf("RSA decryption failed: %v", err)
	}

	// Decrypt the receipt with AES
	encData, _ := base64.StdEncoding.DecodeString(*encrypted.EncryptedReceipt)
	iv := encData[:gcmIVLength]
	ciphertext := encData[gcmIVLength : len(encData)-gcmTagSize]
	tag := encData[len(encData)-gcmTagSize:]

	ciphertextWithTag := make([]byte, len(ciphertext)+len(tag))
	copy(ciphertextWithTag, ciphertext)
	copy(ciphertextWithTag[len(ciphertext):], tag)

	block, _ := newAESCipher(aesKey)
	gcm, _ := newGCM(block)
	decrypted, err := gcm.Open(nil, iv, ciphertextWithTag, nil)
	if err != nil {
		t.Fatalf("AES decryption failed: %v", err)
	}

	if string(decrypted) != plaintext {
		t.Errorf("round-trip failed: got %s, want %s", string(decrypted), plaintext)
	}
}

func TestAESEncryptDecrypt(t *testing.T) {
	key, err := generateAESKey()
	if err != nil {
		t.Fatalf("key generation failed: %v", err)
	}

	plaintext := "Hello, Cheqi!"
	encrypted, err := aesEncrypt([]byte(plaintext), key)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	if encrypted == "" {
		t.Error("encrypted output should not be empty")
	}

	// Verify it's valid base64
	_, err = base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		t.Errorf("encrypted output is not valid base64: %v", err)
	}
}

func TestGenerateAESKey(t *testing.T) {
	key, err := generateAESKey()
	if err != nil {
		t.Fatalf("key generation failed: %v", err)
	}
	if len(key) != aesKeySize {
		t.Errorf("key size = %d, want %d", len(key), aesKeySize)
	}

	// Two keys should be different
	key2, _ := generateAESKey()
	if string(key) == string(key2) {
		t.Error("two generated keys should not be identical")
	}
}

func TestParseRSAPublicKey(t *testing.T) {
	_, pubB64 := generateTestKeyPair(t)

	key, err := parseRSAPublicKey(pubB64)
	if err != nil {
		t.Fatalf("failed to parse public key: %v", err)
	}
	if key == nil {
		t.Error("parsed key should not be nil")
	}
	if key.N == nil {
		t.Error("key modulus should not be nil")
	}
}

func TestParseRSAPublicKey_Invalid(t *testing.T) {
	_, err := parseRSAPublicKey("not-a-valid-key")
	if err == nil {
		t.Error("expected error for invalid key")
	}
}
