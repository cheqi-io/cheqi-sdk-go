package receipt

import (
	"testing"

	"github.com/cheqi-io/cheqi-sdk-go/models"
)

func TestBuildEnvelopeForRecipient_CheqiOnly(t *testing.T) {
	cheqiFormat := models.RecipientDtoAcceptedFormatsCHEQI
	formats := []models.RecipientDtoAcceptedFormats{cheqiFormat}
	recipient := &models.RecipientDto{
		AcceptedFormats: &formats,
	}

	cheqiReceipt := &models.CheqiReceipt{}
	response := &models.ReceiptTemplateResponse{
		Cheqi: cheqiReceipt,
		Ubl:   models.Ptr("<xml>test</xml>"),
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.CheqiReceipt == nil {
		t.Error("expected CheqiReceipt to be set")
	}
	if envelope.UblXml != "" {
		t.Error("expected UblXml to be empty for CHEQI-only recipient")
	}
}

func TestBuildEnvelopeForRecipient_UblOnly(t *testing.T) {
	ublFormat := models.RecipientDtoAcceptedFormatsUBLXML
	formats := []models.RecipientDtoAcceptedFormats{ublFormat}
	recipient := &models.RecipientDto{
		AcceptedFormats: &formats,
	}

	ublContent := "<PurchaseReceipt>test</PurchaseReceipt>"
	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		Ubl:   &ublContent,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.CheqiReceipt != nil {
		t.Error("expected CheqiReceipt to be nil for UBL-only recipient")
	}
	if envelope.UblXml != ublContent {
		t.Errorf("UblXml = %s, want %s", envelope.UblXml, ublContent)
	}
}

func TestBuildEnvelopeForRecipient_BothFormats(t *testing.T) {
	formats := []models.RecipientDtoAcceptedFormats{
		models.RecipientDtoAcceptedFormatsCHEQI,
		models.RecipientDtoAcceptedFormatsUBLXML,
	}
	recipient := &models.RecipientDto{
		AcceptedFormats: &formats,
	}

	ublContent := "<PurchaseReceipt>test</PurchaseReceipt>"
	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		Ubl:   &ublContent,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.CheqiReceipt == nil {
		t.Error("expected CheqiReceipt to be set")
	}
	if envelope.UblXml != ublContent {
		t.Errorf("UblXml = %s, want %s", envelope.UblXml, ublContent)
	}
}

func TestBuildEnvelopeForRecipient_NilFormats(t *testing.T) {
	recipient := &models.RecipientDto{
		AcceptedFormats: nil,
	}

	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		Ubl:   models.Ptr("<xml/>"),
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.CheqiReceipt != nil {
		t.Error("expected CheqiReceipt to be nil when no formats accepted")
	}
	if envelope.UblXml != "" {
		t.Error("expected UblXml to be empty when no formats accepted")
	}
}

func TestBuildEnvelopeForRecipient_VatMetadata(t *testing.T) {
	formats := []models.RecipientDtoAcceptedFormats{models.RecipientDtoAcceptedFormatsCHEQI}
	recipient := &models.RecipientDto{
		AcceptedFormats: &formats,
	}

	vatMeta := &models.VatMetadata{}
	response := &models.ReceiptTemplateResponse{
		Cheqi:       &models.CheqiReceipt{},
		VatMetadata: vatMeta,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.VatMetadata == nil {
		t.Error("expected VatMetadata to be set")
	}
}

func TestBuildEnvelopeForRecipient_NilUblResponse(t *testing.T) {
	formats := []models.RecipientDtoAcceptedFormats{models.RecipientDtoAcceptedFormatsUBLXML}
	recipient := &models.RecipientDto{
		AcceptedFormats: &formats,
	}

	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		Ubl:   nil,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.UblXml != "" {
		t.Error("expected UblXml to be empty when response.Ubl is nil")
	}
}
