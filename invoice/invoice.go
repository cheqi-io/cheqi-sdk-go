// Package invoice tells buyers when their invoice was paid.
package invoice

import (
	"context"
	"time"

	"github.com/cheqi-io/cheqi-sdk-go/httpclient"
)

// Service confirms invoice payments. Issue the invoice itself with receipt.Service.IssueReceipt,
// using the buyer's InvoiceGrantId and an amount due above zero.
type Service struct{ client *httpclient.Client }

// NewService creates an invoice service.
func NewService(c *httpclient.Client) *Service { return &Service{c} }

// ConfirmPayment tells the buyer that you received the full payment. Only the calendar date of
// paidAt, in its own time zone, is sent. It is safe to repeat.
func (s *Service) ConfirmPayment(ctx context.Context, cheqiReceiptID string, paidAt time.Time) error {
	return s.client.ConfirmInvoicePayment(ctx, cheqiReceiptID, paidAt)
}

// WithdrawPayment removes a confirmation after a reversal or a mistake. It is safe to repeat.
func (s *Service) WithdrawPayment(ctx context.Context, cheqiReceiptID string) error {
	return s.client.WithdrawInvoicePayment(ctx, cheqiReceiptID)
}
