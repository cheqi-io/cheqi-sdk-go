# Cheqi Go SDK

The Cheqi Go SDK provides receipt generation, customer matching, encryption, decryption, verification, and credit note workflows for the Cheqi API.

## Installation

```bash
go get github.com/cheqi-io/cheqi-sdk-go
```

## Creating an SDK client

Use either an API key or per-request access tokens, depending on your integration model.

```go
package main

import (
	"log"
	"os"

	"github.com/cheqi-io/cheqi-sdk-go"
)

func main() {
	logger := log.New(os.Stdout, "cheqi-sdk ", log.LstdFlags)

	sdk, err := cheqi.NewSDK(
		cheqi.WithEnvironment(cheqi.Sandbox),
		cheqi.WithAPIKey("sk_test_..."),
		cheqi.WithTimeout(30),
		cheqi.WithMaxRetries(3),
		cheqi.WithLogger(logger),
	)
	if err != nil {
		panic(err)
	}

	_ = sdk
}
```

## Authentication modes

- API key mode: use `WithAPIKey(...)` when your application issues receipts directly for its own company context.
- OAuth mode: omit `WithAPIKey(...)` and pass an access token to the methods that require it when you are acting on behalf of merchants or other third parties.

The SDK keeps API key configuration optional so both models remain supported.

## Logging

The SDK does not log anything unless you explicitly opt in with `WithLogger(...)`.

When a logger is configured, the SDK only emits sanitized operational logs such as:

- request start and completion
- retry attempts and backoff
- high-level workflow decisions such as customer match or email fallback

The SDK does not log:

- request or response bodies
- API keys, access tokens, or private keys
- emails, pairing codes, payment identifiers, or other customer identifiers
- encrypted payloads

## Validation behavior

The SDK now fails fast on local validation errors before making network calls when it can determine the request cannot succeed.

Examples:

- missing access token for token-based operations
- missing `CheqiReceiptId` for credit note workflows
- empty recipient IDs or public keys before encryption
- empty recipient format sets or empty delivery envelopes
- empty template hashes, match IDs, or parent receipt IDs before submission

Validation and workflow failures are returned as structured SDK errors where possible:

- `*models.SDKError` for local SDK validation/workflow failures
- `*models.APIError` for API and transport-layer request failures
- `*models.EncryptionError` / `*models.DecryptionError` for crypto failures

## Notification display codes

The complete receipt workflow can attach a notification display code to each encrypted receipt request. Use this when the receipt notification should include a scannable barcode or QR-style code.

```go
notificationCode := &models.NotificationDisplayCode{
	Type: models.QRCODE,
	Data: "https://example.com/order/123",
}

result, err := sdk.ReceiptService().ProcessCompleteReceiptWithAPIKeyAndNotification(
	context.Background(),
	identificationDetails,
	receiptTemplate,
	notificationCode,
)
if err != nil {
	return err
}

_ = result
```

For OAuth access-token flows, use `ProcessCompleteReceiptWithNotification(...)`.

## Store management

The SDK exposes store/location management through `StoreService()`. These methods require an OAuth access token with the appropriate store scopes.

```go
store, err := sdk.StoreService().CreateStore(
	context.Background(),
	companyID,
	&models.CreateStoreRequest{
		StoreName: "Amsterdam Central",
		StoreCode: "AMS-001",
		AddressDto: models.AddressDTO{
			StreetName:     "Kalverstraat 1",
			CityName:       "Amsterdam",
			PostalZone:     "1012NX",
			CountryIsoCode: "NL",
		},
	},
	accessToken,
)
if err != nil {
	return err
}

stores, err := sdk.StoreService().GetActiveStores(context.Background(), companyID, accessToken)
if err != nil {
	return err
}

_ = store
_ = stores
```

Available store operations are `CreateStore`, `GetStores`, `GetActiveStores`, `GetStore`, `UpdateStore`, `DeleteStore`, `ActivateStore`, and `DeactivateStore`.

## Deterministic template hashing

Receipt and credit note workflows compute `templateHash` from RFC 8785 canonicalized Cheqi JSON before hashing. This makes the hash deterministic and aligned with the verification utilities in the SDK.

If you previously depended on the older non-canonical template hash behavior, expect the resulting hash values to change.

## Verification

The verification service exposes helpers for deterministic hashing and canonicalization:

- `CalculateCheqiReceiptHash`
- `CalculateCheqiReceiptHashFromObject`
- `CalculateUblXmlHash`
- `CanonicalizeCheqiReceipt`
- `CanonicalizeCheqiReceiptFromObject`
- `CanonicalizeUblXml`

## Development

Run the local verification steps with:

```bash
GOCACHE=/tmp/go-build go test ./...
GOCACHE=/tmp/go-build go vet ./...
```
