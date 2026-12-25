# Cheqi Go SDK

Issue receipts and credit notes from Go, encrypt receipt downloads, and manage stores and receipt destinations. The SDK validates the issuer’s definitive receipt values locally and encrypts the validated JSON for each matched recipient.

## Installation

The SDK requires Go 1.24 or newer.

```sh
go get github.com/cheqi-io/cheqi-sdk-go
```

```go
sdk, err := cheqi.NewSDK(
    cheqi.WithEnvironment(cheqi.Sandbox),
    cheqi.WithAPIKey(os.Getenv("CHEQI_API_KEY")),
)
if err != nil {
    return err
}
```

Use `cheqi.Production` or `cheqi.Test` for the other hosted environments. With a custom API origin, set `WithCustomEndpoint` and `WithReceiptDownloadBaseURL` to the corresponding API and customer-facing receipt URLs.

## Validate a receipt

Decode the issuer’s JSON into `models.ReceiptPayload`, or build that struct directly. Monetary fields use `models.Decimal`, which accepts decimal text such as `"8.9050000000000001"`. Use `models.Ptr` for pointer fields when constructing a payload. The [example receipt](validation/testdata/receipt-payload.json) contains the amounts, tax breakdown and payment details of a valid invoice.

```go
var payload models.ReceiptPayload
if err := json.Unmarshal(receiptJSON, &payload); err != nil {
    return err
}

report, err := sdk.ReceiptService().Validate(ctx, &payload)
if err != nil {
    return err
}
if !report.Valid {
    for _, issue := range report.Issues {
        fmt.Printf("%s [%s] %s\n", issue.Path, issue.RuleID, issue.Message)
    }
    return errors.New("receipt needs correction")
}
```

Validation works offline. To check raw JSON, including malformed input, use `validation.ValidateJSON(ctx, receiptJSON)`. Issuance runs validation automatically. A rejected payload produces a `*models.SDKError` with the full `ValidationReport` before the SDK contacts Cheqi.

## Issue and recover receipts

For digital receipts and credit notes, the SDK embeds the seller returned by Cheqi in `supplierParty` before encrypting each wallet or Direct copy. The matched seller replaces any seller supplied by the caller. When rebuilding a receipt from a recovered match, the SDK uses that match’s seller. Download fallback needs no seller lookup.

```go
details := &models.IdentificationDetails{PairingCode: models.Ptr(pairingCode)}
result, err := sdk.ReceiptService().IssueReceipt(ctx, details, &payload, nil)
if err != nil {
    return err
}
```

The last argument is the optional store UUID. Use the result state to determine what to do next.

| State | Merchant action |
| --- | --- |
| `receipt.DigitalSubmitted` | Record the accepted Cheqi receipt ID. |
| `receipt.DigitalPending` | Persist the match ID and any prepared download. Call `ResumeReceipt` with the original payload and store ID after the indicated delay. |
| `receipt.DigitalExpired` | Record that the digital match expired. |
| `receipt.DownloadFallback` | Present the download URL when available. Persist a prepared download for replay with `UploadPreparedDownload`. When `DownloadEnvelopeRequired` is set, call `CompleteDownloadFallback` with a locally generated envelope. |
| `receipt.EmailFallback` | When `EmailReceiptRequired` is set, use `SendReceiptViaEmail` with the customer’s email and a generated Cheqi receipt. |

Use `IssueDownloadReceipt` with payment details for an explicit download without matching. A prepared download contains a secret URL fragment and an encrypted upload request. Persist the pair securely and pass the same prepared value to each upload attempt. Only the encrypted request goes to the API.

For lower-level digital delivery, use `GetMatch`, `GenerateEncryptedReceiptEnvelope` (or `GenerateEncryptedReceiptEnvelopeFromMatch` for a retrieved match), and `SubmitEncryptedReceipt`. Automatic retries apply to match resolution and retrieval. The caller owns submission recovery.

## Send an unpaid invoice

An unpaid invoice is a normal receipt with an amount still due. The buyer approves you once through Cheqi OAuth with the `invoice:send` scope. Exchanging the authorization code returns `invoice_grant_id`. Store it and use it, without other identifiers, for every invoice to that buyer.

```go
invoice, err := sdk.ReceiptService().IssueReceipt(ctx,
    &models.IdentificationDetails{InvoiceGrantId: &invoiceGrantID}, payload, nil)
```

Set these payment details:

- `PaidAmount` and `AmountDue`: what was paid and what is still due.
- `PaymentMeansCode` `58` (SEPA transfer) or `30` (bank transfer), with your IBAN in `AccountIdentifier`.
- `DueDate`, and `PaymentTerms` for extra conditions.
- `PaymentUrl`: an optional HTTPS payment link. Buyers see it alongside your IBAN.

Issuance fails with a customer-not-found error if the buyer withdrew approval or has no wallet or app that can receive invoices.

When you have received the full payment, confirm it so the buyer sees the invoice as paid. Do not send a second receipt. Both calls are safe to repeat.

```go
err = sdk.InvoiceService().ConfirmPayment(ctx, cheqiReceiptID, paidAt)

// After a reversal or a mistake:
err = sdk.InvoiceService().WithdrawPayment(ctx, cheqiReceiptID)
```

## Authentication and other services

Use the configured API key or attach a company OAuth token to a call.

```go
ctx = cheqi.WithRequestOptions(ctx, cheqi.RequestOptions{
    AccessToken: accessToken,
    Timeout:     10 * time.Second,
    MaxRetries:  models.Ptr(1),
})
```

- `OAuthService().RequestAccessToken` exchanges client credentials and a grant ID for a company token.
- `CreditNoteService().IssueCreditNote` encrypts a digital credit note for the resolved recipients. For a wallet download, use `CreditNoteService().PrepareDownload` and `ReceiptService().UploadPreparedDownload`. Supply the credit note’s document number, original document reference, and `taxesApplied`.
- `DecryptionService().DecryptDelivery` and `DecryptWebhookReceipt` open delivered envelopes. `DecryptCreditNoteInitiationRequest` decrypts and validates customer returns.
- `CompanyService()` provides employee invitations and receipt destination registration, listing, queue retrieval, acknowledgement, and deactivation. `WebhookService().UpdateSubscriptionURL` updates a subscription.
- `StoreService()` provides create, list, get, update, activate, deactivate, and delete operations. Its existing token argument accepts an empty string when the context or SDK supplies the credential.
- `VerificationService()` provides Cheqi JSON and UBL XML canonicalization and hashing. `WithLogger` enables operational request logging.

The older `ProcessCompleteReceipt`, `ProcessCompleteCreditNote` and template-generation helpers target deployments that still provide the template API. Use `IssueReceipt` and `IssueCreditNote` with the current production API. Regenerated model fields follow the production schema, so integrations upgrading from template models may need source changes.

## Development

```sh
make fetch-spec env=PROD
make generate
make build
make test
make vet
```

The generator overlay preserves exact decimals and distinguishes absent issuer facts from explicit zero values. The embedded validator and its reference cases come from the Java 3.2.0 release. Its engine revision and checksum are recorded in [the validator manifest](validation/manifest.json).
