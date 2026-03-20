package models

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// fixturesDir returns the absolute path to the shared test-fixtures directory.
func fixturesDir() string {
	_, thisFile, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(thisFile), "..", "..", "..", "schemas", "test-fixtures")
}

// parseFixture reads a fixture file and returns a generic map.
func parseFixture(t *testing.T, filename string) map[string]interface{} {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixturesDir(), filename))
	if err != nil {
		t.Fatalf("failed to read %s: %v", filename, err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("failed to parse %s: %v", filename, err)
	}
	return m
}

func str(v interface{}) string {
	return fmt.Sprintf("%v", v)
}

func TestSchemaConformance_FullReceipt(t *testing.T) {
	m := parseFixture(t, "valid-receipt-full.json")

	// Top-level fields
	if str(m["documentNumber"]) != "REC-2024-001234" {
		t.Errorf("documentNumber: got %v", m["documentNumber"])
	}
	if str(m["currency"]) != "EUR" {
		t.Errorf("currency: got %v", m["currency"])
	}
	if str(m["totalAmount"]) != "51.43" {
		t.Errorf("totalAmount: got %v", m["totalAmount"])
	}
	if str(m["receiptSubtotal"]) != "45" {
		// Accept both "45" and "45.00" depending on JSON encoding
		if str(m["receiptSubtotal"]) != "45.00" {
			t.Errorf("receiptSubtotal: got %v", m["receiptSubtotal"])
		}
	}
	if str(m["note"]) != "Thank you for your purchase!" {
		t.Errorf("note: got %v", m["note"])
	}
	if str(m["verificationNonce"]) != "abc123def456" {
		t.Errorf("verificationNonce: got %v", m["verificationNonce"])
	}

	// Products
	products := m["products"].([]interface{})
	if len(products) != 2 {
		t.Fatalf("len(products): got %d, want 2", len(products))
	}
	p0 := products[0].(map[string]interface{})
	if str(p0["name"]) != "Organic Coffee Beans 500g" {
		t.Errorf("products[0].name: got %v", p0["name"])
	}
	if str(p0["identifier"]) != "PROD-001" {
		t.Errorf("products[0].identifier: got %v", p0["identifier"])
	}
	if str(p0["brandName"]) != "BeanCraft" {
		t.Errorf("products[0].brandName: got %v", p0["brandName"])
	}
	if str(p0["unitCode"]) != "EA" {
		t.Errorf("products[0].unitCode: got %v", p0["unitCode"])
	}

	p1 := products[1].(map[string]interface{})
	if str(p1["name"]) != "Reusable Coffee Cup" {
		t.Errorf("products[1].name: got %v", p1["name"])
	}

	// Product-level taxes
	p0Taxes := p0["taxes"].([]interface{})
	if len(p0Taxes) != 1 {
		t.Fatalf("len(products[0].taxes): got %d", len(p0Taxes))
	}
	p0Tax := p0Taxes[0].(map[string]interface{})
	if str(p0Tax["type"]) != "VAT" {
		t.Errorf("products[0].taxes[0].type: got %v", p0Tax["type"])
	}
	if str(p0Tax["rate"]) != "21" {
		t.Errorf("products[0].taxes[0].rate: got %v", p0Tax["rate"])
	}

	// Product-level discounts
	p0Discounts := p0["discounts"].([]interface{})
	if len(p0Discounts) != 1 {
		t.Fatalf("len(products[0].discounts): got %d", len(p0Discounts))
	}
	p0Disc := p0Discounts[0].(map[string]interface{})
	if str(p0Disc["label"]) != "Loyalty discount" {
		t.Errorf("products[0].discounts[0].label: got %v", p0Disc["label"])
	}

	// Receipt-level taxes
	taxes := m["taxes"].([]interface{})
	if len(taxes) != 1 {
		t.Fatalf("len(taxes): got %d", len(taxes))
	}
	tax0 := taxes[0].(map[string]interface{})
	if str(tax0["type"]) != "VAT" {
		t.Errorf("taxes[0].type: got %v", tax0["type"])
	}
	if str(tax0["rate"]) != "21" {
		t.Errorf("taxes[0].rate: got %v", tax0["rate"])
	}

	// Receipt-level discounts and charges
	discounts := m["discounts"].([]interface{})
	if len(discounts) != 1 {
		t.Fatalf("len(discounts): got %d", len(discounts))
	}
	charges := m["charges"].([]interface{})
	if len(charges) != 1 {
		t.Fatalf("len(charges): got %d", len(charges))
	}

	// Barcodes
	barcodes := m["barcodes"].([]interface{})
	if len(barcodes) != 1 {
		t.Fatalf("len(barcodes): got %d", len(barcodes))
	}
	bc0 := barcodes[0].(map[string]interface{})
	if str(bc0["type"]) != "QR_CODE" {
		t.Errorf("barcodes[0].type: got %v", bc0["type"])
	}

	// Identifiers
	ids := m["identifiers"].([]interface{})
	if len(ids) != 1 {
		t.Fatalf("len(identifiers): got %d", len(ids))
	}
	id0 := ids[0].(map[string]interface{})
	if str(id0["type"]) != "order_number" {
		t.Errorf("identifiers[0].type: got %v", id0["type"])
	}
	if str(id0["value"]) != "ORD-5678" {
		t.Errorf("identifiers[0].value: got %v", id0["value"])
	}

	// SellingParty
	sp := m["sellingParty"].(map[string]interface{})
	if str(sp["companyName"]) != "CoffeeShop BV" {
		t.Errorf("sellingParty.companyName: got %v", sp["companyName"])
	}
	if str(sp["taxNumber"]) != "NL123456789B01" {
		t.Errorf("sellingParty.taxNumber: got %v", sp["taxNumber"])
	}

	// PaymentInfo
	pi := m["paymentInfo"].(map[string]interface{})
	if str(pi["paymentType"]) != "CARD_PAYMENT" {
		t.Errorf("paymentInfo.paymentType: got %v", pi["paymentType"])
	}
	if str(pi["lastFourDigits"]) != "4242" {
		t.Errorf("paymentInfo.lastFourDigits: got %v", pi["lastFourDigits"])
	}
}

func TestSchemaConformance_MinimalReceipt(t *testing.T) {
	m := parseFixture(t, "valid-receipt-minimal.json")

	if str(m["documentNumber"]) != "REC-MIN-001" {
		t.Errorf("documentNumber: got %v", m["documentNumber"])
	}
	if str(m["currency"]) != "USD" {
		t.Errorf("currency: got %v", m["currency"])
	}

	products := m["products"].([]interface{})
	if len(products) != 1 {
		t.Fatalf("len(products): got %d, want 1", len(products))
	}
	p0 := products[0].(map[string]interface{})
	if str(p0["name"]) != "Simple Item" {
		t.Errorf("products[0].name: got %v", p0["name"])
	}

	taxes := m["taxes"].([]interface{})
	if len(taxes) != 1 {
		t.Fatalf("len(taxes): got %d", len(taxes))
	}
	if str(taxes[0].(map[string]interface{})["type"]) != "VAT" {
		t.Errorf("taxes[0].type: got %v", taxes[0])
	}

	// Optional fields should be absent
	for _, key := range []string{"discounts", "charges", "barcodes", "sellingParty", "receivingParty", "paymentInfo", "note", "verificationNonce"} {
		if v, ok := m[key]; ok && v != nil {
			t.Errorf("%s should be absent in minimal receipt, got %v", key, v)
		}
	}
}

func TestSchemaConformance_CheqiReceiptRawMessage(t *testing.T) {
	data, err := os.ReadFile(filepath.Join(fixturesDir(), "valid-receipt-full.json"))
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	// CheqiReceipt wraps json.RawMessage — verify it round-trips.
	var cr CheqiReceipt
	if err := json.Unmarshal(data, &cr); err != nil {
		t.Fatalf("failed to unmarshal into CheqiReceipt: %v", err)
	}

	marshaled, err := json.Marshal(cr)
	if err != nil {
		t.Fatalf("failed to marshal CheqiReceipt: %v", err)
	}

	var check map[string]interface{}
	if err := json.Unmarshal(marshaled, &check); err != nil {
		t.Fatalf("failed to re-parse: %v", err)
	}
	if str(check["documentNumber"]) != "REC-2024-001234" {
		t.Errorf("round-trip documentNumber: got %v", check["documentNumber"])
	}
}
