package document

import (
	"encoding/json"

	"github.com/cheqi-io/cheqi-sdk-go/models"
)

// WithSupplierParty enriches a digital copy without converting receipt amounts to float64.
func WithSupplierParty(data []byte, supplier *models.ReceiptSupplierParty) ([]byte, error) {
	if supplier == nil {
		return data, nil
	}
	var document map[string]json.RawMessage
	if err := json.Unmarshal(data, &document); err != nil || document == nil {
		return nil, models.NewSDKError("expected a JSON document object", models.ErrorCodeValidation, 400, err)
	}
	seller, err := json.Marshal(supplier)
	if err != nil {
		return nil, err
	}
	document["supplierParty"] = seller
	return json.Marshal(document)
}
