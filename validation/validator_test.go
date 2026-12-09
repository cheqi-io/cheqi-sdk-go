package validation

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/cheqi-io/cheqi-sdk-go/utils"
)

func TestJavaReferenceReports(t *testing.T) {
	f, err := os.Open("testdata/parity-cases.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var cases []struct{ Name, Input, Expected string }
	if err = json.NewDecoder(r).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 42 {
		t.Fatalf("expected 42 reference cases, got %d", len(cases))
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			var want models.InvoiceValidationReport
			if err := json.Unmarshal([]byte(c.Expected), &want); err != nil {
				t.Fatal(err)
			}
			got, err := ValidateJSON(context.Background(), []byte(c.Input))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(*got, want) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}
func TestTypedPayloadPrecision(t *testing.T) {
	b, err := os.ReadFile("testdata/receipt-payload.json")
	if err != nil {
		t.Fatal(err)
	}
	var p models.ReceiptPayload
	if err = json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	p.Products[0].UnitPrice = "8.9050000000000001"
	data, err := RequireValidJSON(context.Background(), &p)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Products []struct{ UnitPrice string } }
	if err = json.Unmarshal(data, &doc); err != nil || doc.Products[0].UnitPrice != "8.9050000000000001" {
		t.Fatalf("lost decimal precision: %s (%v)", data, err)
	}
}

func TestTypedPayloadHashMatchesJava320(t *testing.T) {
	b, err := os.ReadFile("testdata/receipt-payload.json")
	if err != nil {
		t.Fatal(err)
	}
	var p models.ReceiptPayload
	if err = json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	data, err := RequireValidJSON(context.Background(), &p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := utils.RFC8785Hash(string(data))
	if err != nil {
		t.Fatal(err)
	}
	// Computed with the Java 3.2.0 ReceiptPayloadValidator and RFC8785Canonicalizer.
	const want = "fd4286c4562f18ba541407dfaff51f5cde0ad11d689833600acc240d82146665"
	if got != want {
		t.Fatalf("Go payload hash %s differs from Java %s: %s", got, want, data)
	}
}

func TestConcurrentValidationUsesSeparateMemory(t *testing.T) {
	b, err := os.ReadFile("testdata/receipt-payload.json")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 12 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			input := b
			if i%2 == 1 {
				input = []byte("{")
			}
			report, err := ValidateJSON(t.Context(), input)
			if err != nil || report.Valid != (i%2 == 0) {
				t.Fatalf("unexpected report %v, error %v", report, err)
			}
		})
	}
}
