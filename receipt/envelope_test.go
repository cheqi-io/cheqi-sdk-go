package receipt

import (
	"testing"

	"github.com/cheqi-io/cheqi-sdk-go/models"
)

func TestBuildEnvelopeForRecipient_CheqiOnly(t *testing.T) {
	cheqiFormat := models.CHEQI
	formats := []models.ReceiptFormat{cheqiFormat}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	cheqiReceipt := &models.CheqiReceipt{}
	response := &models.ReceiptTemplateResponse{
		Cheqi: cheqiReceipt,
		UblPurchaseReceipt:   models.Ptr("<xml>test</xml>"),
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.Cheqi == nil {
		t.Error("expected Cheqi to be set")
	}
	if envelope.UblPurchaseReceipt != nil {
		t.Error("expected UblPurchaseReceipt to be empty for CHEQI-only recipient")
	}
}

func TestBuildEnvelopeForRecipient_UblOnly(t *testing.T) {
	ublFormat := models.UBLPURCHASERECEIPT
	formats := []models.ReceiptFormat{ublFormat}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	ublContent := "<PurchaseReceipt>test</PurchaseReceipt>"
	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		UblPurchaseReceipt:   &ublContent,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.Cheqi != nil {
		t.Error("expected Cheqi to be nil for UBL-only recipient")
	}
	if envelope.UblPurchaseReceipt == nil || *envelope.UblPurchaseReceipt != ublContent {
		t.Errorf("UblPurchaseReceipt = %v, want %s", envelope.UblPurchaseReceipt, ublContent)
	}
}

func TestBuildEnvelopeForRecipient_BothFormats(t *testing.T) {
	formats := []models.ReceiptFormat{
		models.CHEQI,
		models.UBLPURCHASERECEIPT,
	}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	ublContent := "<PurchaseReceipt>test</PurchaseReceipt>"
	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		UblPurchaseReceipt:   &ublContent,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.Cheqi == nil {
		t.Error("expected Cheqi to be set")
	}
	if envelope.UblPurchaseReceipt == nil || *envelope.UblPurchaseReceipt != ublContent {
		t.Errorf("UblPurchaseReceipt = %v, want %s", envelope.UblPurchaseReceipt, ublContent)
	}
}

func TestBuildEnvelopeForRecipient_CheqiAndInvoiceFormats(t *testing.T) {
	formats := []models.ReceiptFormat{
		models.CHEQI,
		models.UBLINVOICE,
	}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	invoiceContent := "<Invoice>test</Invoice>"
	response := &models.ReceiptTemplateResponse{
		Cheqi:      &models.CheqiReceipt{},
		UblInvoice: &invoiceContent,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.Cheqi == nil {
		t.Error("expected Cheqi to be set")
	}
	if envelope.UblInvoice == nil || *envelope.UblInvoice != invoiceContent {
		t.Errorf("UblInvoice = %v, want %s", envelope.UblInvoice, invoiceContent)
	}
}

func TestBuildEnvelopeForRecipient_InvoiceOnly(t *testing.T) {
	invoiceFormat := models.UBLINVOICE
	formats := []models.ReceiptFormat{invoiceFormat}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	invoiceContent := "<Invoice>test</Invoice>"
	response := &models.ReceiptTemplateResponse{
		Cheqi:      &models.CheqiReceipt{},
		UblInvoice: &invoiceContent,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.Cheqi != nil {
		t.Error("expected Cheqi to be nil for UBL invoice-only recipient")
	}
	if envelope.UblInvoice == nil || *envelope.UblInvoice != invoiceContent {
		t.Errorf("UblInvoice = %v, want %s", envelope.UblInvoice, invoiceContent)
	}
}

func TestBuildEnvelopeForRecipient_NilFormats(t *testing.T) {
	recipient := &models.MatchedRecipient{
		AcceptedFormats: nil,
	}

	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		UblPurchaseReceipt:   models.Ptr("<xml/>"),
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.Cheqi != nil {
		t.Error("expected Cheqi to be nil when no formats accepted")
	}
	if envelope.UblPurchaseReceipt != nil {
		t.Error("expected UblPurchaseReceipt to be empty when no formats accepted")
	}
}

func TestBuildEnvelopeForRecipient_VatMetadata(t *testing.T) {
	formats := []models.ReceiptFormat{models.CHEQI}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	vatMeta := &models.VatMetadata{}
	response := &models.ReceiptTemplateResponse{
		Cheqi:       &models.CheqiReceipt{},
		VatMetadata: vatMeta,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.VatMetaData == nil {
		t.Error("expected VatMetaData to be set")
	}
}

func TestBuildEnvelopeForRecipient_NilUblResponse(t *testing.T) {
	formats := []models.ReceiptFormat{models.UBLPURCHASERECEIPT}
	recipient := &models.MatchedRecipient{
		AcceptedFormats: &formats,
	}

	response := &models.ReceiptTemplateResponse{
		Cheqi: &models.CheqiReceipt{},
		UblPurchaseReceipt:   nil,
	}

	envelope := buildEnvelopeForRecipient(recipient, response)

	if envelope.UblPurchaseReceipt != nil {
		t.Error("expected UblPurchaseReceipt to be empty when response.UblPurchaseReceipt is nil")
	}
}
