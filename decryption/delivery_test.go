package decryption_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/cheqi-io/cheqi-sdk-go/decryption"
	"github.com/cheqi-io/cheqi-sdk-go/encryption"
	"github.com/cheqi-io/cheqi-sdk-go/models"
)

func TestAPIDeliveryWebhookAndReturnDecryption(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	priv, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	private := base64.StdEncoding.EncodeToString(priv)
	recipient := &models.MatchedRecipient{Id: models.Ptr("device"), PublicKey: models.Ptr(base64.StdEncoding.EncodeToString(pub))}
	seal := func(json string) *models.EncryptedReceiptPayload {
		t.Helper()
		d, err := encryption.NewService().EncryptForDevice(json, recipient)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	service := decryption.NewService()
	d := seal(`{"envelopeVersion":2,"cheqiReceiptId":"accepted","documents":{"RECEIPT_PAYLOAD":{"mediaType":"application/json","content":"{}"}}}`)
	hook, err := service.DecryptWebhookReceipt(&models.WebhookReceiptEnvelope{EncryptedEnvelope: &d.EncryptedContent, EncryptedEnvelopeKey: &d.EncryptedAesKey}, private)
	if err != nil {
		t.Fatal(err)
	}
	api, err := service.DecryptDelivery(&models.EncryptedReceiptDeliveryResponse{EncryptedEnvelope: &d.EncryptedContent, EncryptedEnvelopeKey: &d.EncryptedAesKey}, private)
	if err != nil {
		t.Fatal(err)
	}
	if hook.CheqiReceiptId != "accepted" || api.Documents["RECEIPT_PAYLOAD"].Content != "{}" {
		t.Fatal("incorrect decrypted envelope")
	}
	req := models.CreditNoteInitiationRequest{CheqiReceiptId: "original", ReceiptId: "number", LineItems: []models.ReturnLineItem{{ProductId: "sku", Quantity: "0.15", ReasonCode: "DAMAGED"}}, RefundPreference: "BANK_TRANSFER", RefundBankAccount: &models.RefundBankAccount{Iban: "test-account", AccountHolder: "Customer"}}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	sealed := seal(string(data))
	inputs := []decryption.CreditNoteInitiation{
		&models.EncryptedCreditNoteInitiationRequest{EncryptedCreditNoteInitiationRequest: sealed.EncryptedContent, EncryptedSymmetricKey: sealed.EncryptedAesKey},
		&models.EncryptedCreditNoteInitiationRequestResponse{EncryptedCreditNoteInitiationRequest: &sealed.EncryptedContent, EncryptedSymmetricKey: &sealed.EncryptedAesKey},
		&models.WebhookCreditNoteInitiationRequest{EncryptedCreditNoteInitiationRequest: &sealed.EncryptedContent, EncryptedSymmetricKey: &sealed.EncryptedAesKey},
	}
	for _, input := range inputs {
		got, err := service.DecryptCreditNoteInitiationRequest(input, private)
		if err != nil || got.ReceiptId != "number" || got.LineItems[0].Quantity != "0.15" {
			t.Fatalf("invalid return request: %v", err)
		}
	}
	req.RefundBankAccount = nil
	data, err = json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	sealed = seal(string(data))
	_, err = service.DecryptCreditNoteInitiationRequest(&models.WebhookCreditNoteInitiationRequest{EncryptedCreditNoteInitiationRequest: &sealed.EncryptedContent, EncryptedSymmetricKey: &sealed.EncryptedAesKey}, private)
	if err == nil {
		t.Fatal("accepted bank transfer return without bank account")
	}
}
