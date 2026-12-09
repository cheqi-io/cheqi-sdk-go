package decryption

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/cheqi-io/cheqi-sdk-go/encryption"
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

func TestDecryptReceipt_RoundTrip(t *testing.T) {
	privB64, pubB64 := generateTestKeyPair(t)

	encSvc := encryption.NewService()
	decSvc := NewService()

	envelope := &models.LegacyReceiptEnvelope{
		Cheqi:              &models.CheqiReceipt{},
		UblPurchaseReceipt: models.Ptr("<PurchaseReceipt>test</PurchaseReceipt>"),
	}
	envelopeJSON, _ := json.Marshal(envelope)

	recipientID := "rcpt_test"
	recipient := &models.MatchedRecipient{
		Id:        &recipientID,
		PublicKey: &pubB64,
	}

	encrypted, err := encSvc.EncryptReceiptForRecipient(string(envelopeJSON), recipient)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	encReceipt := &models.EncryptedReceipt{
		RecipientID:           recipientID,
		EncryptedReceipt:      encrypted.EncryptedReceipt,
		EncryptedSymmetricKey: encrypted.EncryptedSymmetricKey,
		PublicKey:             pubB64,
	}

	decrypted, err := decSvc.DecryptReceipt(encReceipt, privB64)
	if err != nil {
		t.Fatalf("decryption failed: %v", err)
	}

	if decrypted.ReceiptContent == "" {
		t.Error("decrypted content should not be empty")
	}

	if decrypted.ReceiptEnvelope == nil {
		t.Error("receipt envelope should be parsed")
	}

	if decrypted.ReceiptEnvelope.UblPurchaseReceipt == nil || *decrypted.ReceiptEnvelope.UblPurchaseReceipt != "<PurchaseReceipt>test</PurchaseReceipt>" {
		t.Errorf("UBL Purchase Receipt mismatch: got %v", decrypted.ReceiptEnvelope.UblPurchaseReceipt)
	}
}

func TestDecryptReceipt_WrongKey(t *testing.T) {
	_, pubB64 := generateTestKeyPair(t)
	wrongPrivB64, _ := generateTestKeyPair(t) // different key pair

	encSvc := encryption.NewService()
	decSvc := NewService()

	recipientID := "rcpt_test"
	recipient := &models.MatchedRecipient{
		Id:        &recipientID,
		PublicKey: &pubB64,
	}

	encrypted, err := encSvc.EncryptReceiptForRecipient(`{"test":"data"}`, recipient)
	if err != nil {
		t.Fatalf("encryption failed: %v", err)
	}

	encReceipt := &models.EncryptedReceipt{
		RecipientID:           recipientID,
		EncryptedReceipt:      encrypted.EncryptedReceipt,
		EncryptedSymmetricKey: encrypted.EncryptedSymmetricKey,
	}

	_, err = decSvc.DecryptReceipt(encReceipt, wrongPrivB64)
	if err == nil {
		t.Error("expected error when decrypting with wrong key")
	}
}
