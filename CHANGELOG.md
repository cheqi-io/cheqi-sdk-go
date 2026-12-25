# Changelog

## Unreleased

## 0.4.0

- Send unpaid invoices to a buyer who approved you: use `InvoiceGrantId` as the only identifier in `IssueReceipt`.
- Add `InvoiceService().ConfirmPayment` and `WithdrawPayment` so buyers see when an invoice was paid.
- Refresh models from the OpenAPI specification, including `PaymentUrl`.

## 0.3.0

- Embed the matched seller in encrypted receipts and credit notes and expose the generated credit note payload model.

### Changed

- Added opt-in SDK logging via `WithLogger(...)`.
- Removed raw request body logging and restricted SDK logs to sanitized operational metadata.
- Tightened fail-fast validation for receipt, credit note, HTTP client, encryption, and decryption flows.
- Standardized workflow failures on typed SDK/API errors instead of relying on unstructured wrapped errors.
- Switched receipt and credit-note `templateHash` generation to RFC 8785 canonicalized Cheqi JSON before hashing.

### Added

- Added regression tests for config validation, matching validation, credit note validation, and HTTP client logging/validation behavior.
