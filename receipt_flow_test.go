package cheqi_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"reflect"
	"strings"
	"testing"

	cheqi "github.com/cheqi-io/cheqi-sdk-go"
	"github.com/cheqi-io/cheqi-sdk-go/download"
	"github.com/cheqi-io/cheqi-sdk-go/internal/cryptoutil"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/cheqi-io/cheqi-sdk-go/receipt"
	"github.com/cheqi-io/cheqi-sdk-go/validation"
	"github.com/google/uuid"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type step struct {
	path    string
	status  int
	body    string
	inspect func([]byte)
}

func client(t *testing.T, steps ...step) *cheqi.SDK {
	t.Helper()
	count := 0
	transport := roundTrip(func(req *http.Request) (*http.Response, error) {
		t.Helper()
		if count >= len(steps) {
			t.Fatalf("unexpected %s %s", req.Method, req.URL)
		}
		current := steps[count]
		count++
		if req.URL.EscapedPath() != current.path {
			t.Fatalf("got %s, expected %s", req.URL, current.path)
		}
		if current.inspect != nil {
			b, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatal(err)
			}
			current.inspect(b)
		}
		return &http.Response{StatusCode: current.status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(current.body))}, nil
	})
	t.Cleanup(func() {
		if count != len(steps) {
			t.Errorf("made %d requests, expected %d", count, len(steps))
		}
	})
	sdk, err := cheqi.NewSDK(cheqi.WithEnvironment(cheqi.Sandbox), cheqi.WithHTTPClient(&http.Client{Transport: transport}), cheqi.WithMaxRetries(2), cheqi.WithAPIKey("test-key"))
	if err != nil {
		t.Fatal(err)
	}
	return sdk
}
func payload(t *testing.T) *models.ReceiptPayload {
	t.Helper()
	b, err := os.ReadFile("validation/testdata/receipt-payload.json")
	if err != nil {
		t.Fatal(err)
	}
	var p models.ReceiptPayload
	if err = json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	return &p
}
func TestInvalidPayloadStopsBeforeHTTP(t *testing.T) {
	sdk := client(t)
	p := payload(t)
	p.PaymentDetails.RoundingAmount = nil
	p.PaymentDetails.AmountDue = nil
	_, err := sdk.ReceiptService().IssueReceipt(t.Context(), &models.IdentificationDetails{}, p, nil)
	var sdkErr *models.SDKError
	if !errors.As(err, &sdkErr) || sdkErr.ValidationReport == nil || sdkErr.ValidationReport.Valid {
		t.Fatalf("expected full validation report, got %v", err)
	}
	paths := map[string]bool{}
	for _, issue := range sdkErr.ValidationReport.Issues {
		paths[issue.Path] = true
	}
	if !paths["paymentDetails.roundingAmount"] || !paths["paymentDetails.amountDue"] {
		t.Fatal(paths)
	}
}
func decryptDocument(t *testing.T, d models.EncryptedReceiptPayload, private *rsa.PrivateKey) map[string]json.RawMessage {
	t.Helper()
	key, err := base64.StdEncoding.DecodeString(d.EncryptedAesKey)
	if err != nil {
		t.Fatal(err)
	}
	aesKey, err := rsa.DecryptOAEP(sha256.New(), rand.Reader, private, key, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := cryptoutil.Decrypt(d.EncryptedContent, aesKey)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal([]byte(got), &doc); err != nil {
		t.Fatal(err)
	}
	if string(doc["supplierParty"]) != `{"companyName":"Seller"}` {
		t.Fatal("missing matched seller")
	}
	delete(doc, "supplierParty")
	return doc
}

func TestIssueReceiptEncryptsValidatedSnapshotAndRecoversOriginalSubmission(t *testing.T) {
	p := payload(t)
	original, err := validation.RequireValidJSON(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]*rsa.PrivateKey{}
	recipients := []models.MatchedRecipient{}
	for _, id := range []string{"device-a", "device-b"} {
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			t.Fatal(err)
		}
		keys[id] = key
		pub, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
		if err != nil {
			t.Fatal(err)
		}
		recipients = append(recipients, models.MatchedRecipient{Id: models.Ptr(id), PublicKey: models.Ptr(base64.StdEncoding.EncodeToString(pub))})
	}
	match, _ := json.Marshal(models.RecipientResolutionResponse{RouteFound: models.Ptr(true), SupplierParty: &models.ReceiptSupplierParty{CompanyName: models.Ptr("Seller")}, MatchId: models.Ptr("match/1"), Recipients: &recipients})
	storeID := uuid.New()
	sdk := client(t, step{"/recipient/resolve", 200, string(match), func(b []byte) { p.DocumentNumber = "changed after validation" }}, step{"/receipt/encrypted", 202, `{"state":"IN_PROGRESS","retryAfterSeconds":7}`, func(b []byte) {
		var envelope models.EncryptedReceiptEnvelope
		if err := json.Unmarshal(b, &envelope); err != nil {
			t.Fatal(err)
		}
		if len(envelope.DeviceDeliveries) != 2 || models.Deref(envelope.StoreId) != storeID || envelope.MatchId != "match/1" || strings.Contains(string(b), "documentNumber") {
			t.Fatal("incorrect device submission")
		}
		for _, d := range envelope.DeviceDeliveries {
			doc := decryptDocument(t, d, keys[d.DeviceRecipientId])
			var want map[string]json.RawMessage
			if err := json.Unmarshal(original, &want); err != nil || !reflect.DeepEqual(doc, want) {
				t.Fatal("validated fields changed")
			}
		}
	}}, step{"/recipient/matches/match%2F1", 200, `{"matchId":"match/1","state":"SUBMITTED","submission":{"matchId":"match/1","cheqiReceiptId":"accepted"}}`, nil})
	details := &models.IdentificationDetails{PairingCode: models.Ptr("private-pairing")}
	result, err := sdk.ReceiptService().IssueReceipt(t.Context(), details, p, &storeID)
	if err != nil {
		t.Fatal(err)
	}
	if result.State != receipt.DigitalPending || models.Deref(result.RetryAfterSeconds) != 7 || result.PreparedDownload == nil {
		t.Fatalf("unexpected pending result %+v", result.State)
	}
	link, err := sdk.DownloadService().ParseDownloadURL(result.DownloadURL)
	if err != nil {
		t.Fatal(err)
	}
	fallback, err := sdk.DownloadService().DecryptDownloadEnvelope(result.PreparedDownload.UploadRequest.Ciphertext, link.ContentKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(fallback.Documents) != 1 || fallback.Documents["RECEIPT_PAYLOAD"].Content != string(original) {
		t.Fatal("recovery download did not preserve the validated snapshot")
	}
	result, err = sdk.ReceiptService().ResumeReceipt(t.Context(), result.MatchID, p, nil)
	if err != nil || !result.IsAccepted() || result.PreparedDownload != nil {
		t.Fatalf("unexpected recovered result %v", err)
	}
}

func TestDownloadFailureCanReplayPersistedCiphertext(t *testing.T) {
	var first []byte
	sdk := client(t, step{"/receipt/download", 503, "", func(b []byte) { first = b }}, step{"/receipt/download", 200, `{"cheqiReceiptId":"accepted"}`, func(b []byte) {
		if string(b) != string(first) {
			t.Fatal("replay changed ciphertext")
		}
	}})
	details := &models.IdentificationDetails{PaymentType: models.Ptr(models.PaymentType("CASH"))}
	result, err := sdk.ReceiptService().IssueDownloadReceipt(t.Context(), details, payload(t))
	if err != nil {
		t.Fatal(err)
	}
	if !result.Retryable || result.PreparedDownload == nil {
		t.Fatal("missing prepared download")
	}
	link, err := sdk.DownloadService().ParseDownloadURL(result.DownloadURL)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(first), link.ContentKey) || strings.Contains(string(first), "documentNumber") {
		t.Fatal("plaintext or fragment key in upload")
	}
	env, err := sdk.DownloadService().DecryptDownloadEnvelope(result.PreparedDownload.UploadRequest.Ciphertext, link.ContentKey)
	if err != nil || env.Documents["IDENTIFICATION_DETAILS"].Content == "" {
		t.Fatalf("missing identification details: %v", err)
	}
	b, err := json.Marshal(result.PreparedDownload)
	if err != nil {
		t.Fatal(err)
	}
	var saved download.PreparedReceiptDownload
	if err = json.Unmarshal(b, &saved); err != nil {
		t.Fatal(err)
	}
	accepted, err := sdk.ReceiptService().UploadPreparedDownload(t.Context(), &saved)
	if err != nil || models.Deref(accepted.CheqiReceiptId) != "accepted" {
		t.Fatal(err)
	}
}

func TestCreditNoteWalletDownload(t *testing.T) {
	sdk := client(t)
	doc := map[string]any{"documentNumber": "CN-1", "originatorDocumentReference": "INV-1"}
	d, err := sdk.CreditNoteService().PrepareDownload(map[string]any{"creditNoteTemplateRequest": doc, "taxesApplied": false}, "")
	if err != nil {
		t.Fatal(err)
	}
	link, err := sdk.DownloadService().ParseDownloadURL(d.DownloadURL)
	if err != nil {
		t.Fatal(err)
	}
	e, err := sdk.DownloadService().DecryptDownloadEnvelope(d.UploadRequest.Ciphertext, link.ContentKey)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err = json.Unmarshal([]byte(e.Documents["CREDIT_NOTE_PAYLOAD"].Content), &got); err != nil {
		t.Fatal(err)
	}
	if e.EnvelopeVersion != 2 || e.ReceiptGeneratorVersion != "credit-note-payload-v1" || !reflect.DeepEqual(got, map[string]any{"documentNumber": "CN-1", "originatorDocumentReference": "INV-1", "taxesApplied": false}) {
		t.Fatalf("wrong credit-note document")
	}
}

func TestGrantTokenAndScopedCompanyCalls(t *testing.T) {
	id := uuid.New()
	transport := roundTrip(func(r *http.Request) (*http.Response, error) {
		body := "{}"
		switch r.URL.Path {
		case "/oauth2/token":
			if r.Header.Get("Authorization") != "" {
				t.Fatal("bearer sent to token endpoint")
			}
			var req models.ClientCredentialsTokenRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || models.Deref(req.GrantType) != "client_credentials" {
				t.Fatal("missing client credentials grant")
			}
			body = `{"access_token":"scoped"}`
		case "/company/" + id.String() + "/invite/employees":
			if r.Header.Get("Authorization") != "Bearer scoped" {
				t.Fatal("incorrect scoped credential")
			}
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	sdk, err := cheqi.NewSDK(cheqi.WithEnvironment(cheqi.Test), cheqi.WithAPIKey("default"), cheqi.WithHTTPClient(&http.Client{Transport: transport}))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	token, err := sdk.OAuthService().RequestAccessToken(ctx, &models.ClientCredentialsTokenRequest{ClientId: models.Ptr("client"), ClientSecret: models.Ptr("secret"), GrantId: &id})
	if err != nil {
		t.Fatal(err)
	}
	_, err = sdk.CompanyService().InviteUsers(cheqi.WithRequestOptions(ctx, cheqi.RequestOptions{AccessToken: *token.AccessToken}), id, []string{"merchant@example.test"}, nil)
	if err != nil {
		t.Fatal(err)
	}
}

func TestMatchRecoveryAndFallbackOutcomes(t *testing.T) {
	ctx := cheqi.WithRequestOptions(t.Context(), cheqi.RequestOptions{MaxRetries: models.Ptr(0)})
	cases := []struct {
		name     string
		status   int
		body     string
		resume   bool
		want     receipt.IssueState
		retry    bool
		prepared bool
	}{
		{"match offline", 503, "", false, receipt.DownloadFallback, true, true},
		{"email", 200, `{"routeFound":true,"matchId":"m","deliveryRouteType":"EMAIL_FALLBACK"}`, false, receipt.EmailFallback, false, false},
		{"download envelope required", 200, `{"routeFound":true,"matchId":"m","deliveryRouteType":"DOWNLOAD_FALLBACK"}`, false, receipt.DownloadFallback, false, false},
		{"resume expired", 410, "", true, receipt.DigitalExpired, false, false},
		{"resume in progress", 200, `{"matchId":"m","state":"IN_PROGRESS","retryAfterSeconds":3}`, true, receipt.DigitalPending, true, false},
		{"resume unreachable", 503, "", true, receipt.DigitalPending, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := "/recipient/resolve"
			if tc.resume {
				path = "/recipient/matches/m"
			}
			s := client(t, step{path: path, status: tc.status, body: tc.body}).ReceiptService()
			var result *receipt.ReceiptResult
			var err error
			if tc.resume {
				result, err = s.ResumeReceipt(ctx, "m", payload(t), nil)
			} else {
				result, err = s.IssueReceipt(ctx, &models.IdentificationDetails{PairingCode: models.Ptr("pair")}, payload(t), nil)
			}
			if err != nil {
				t.Fatal(err)
			}
			if result.State != tc.want || result.Retryable != tc.retry || (result.PreparedDownload != nil) != tc.prepared {
				t.Fatalf("unexpected state %s retryable=%t prepared=%t", result.State, result.Retryable, result.PreparedDownload != nil)
			}
			if tc.name == "email" && !result.EmailReceiptRequired || tc.name == "download envelope required" && !result.DownloadEnvelopeRequired {
				t.Fatal("missing fallback action")
			}
		})
	}
}

func TestIssueCreditNotePostsOnlyEncryptedDeviceDeliveries(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pub, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	match, _ := json.Marshal(models.RecipientResolutionResponse{RouteFound: models.Ptr(true), SupplierParty: &models.ReceiptSupplierParty{CompanyName: models.Ptr("Seller")}, MatchId: models.Ptr("match"), Recipients: &[]models.MatchedRecipient{{Id: models.Ptr("one"), PublicKey: models.Ptr(base64.StdEncoding.EncodeToString(pub))}}})
	sdk := client(t, step{"/recipient/resolve", 200, string(match), nil}, step{"/credit-note/encrypted", 200, `{"matchId":"match","cheqiReceiptId":"child"}`, func(body []byte) {
		var e models.EncryptedCreditNoteEnvelope
		if err := json.Unmarshal(body, &e); err != nil || e.ParentCheqiReceiptId != "parent" || len(e.DeviceDeliveries) != 1 || e.DeviceDeliveries[0].DeviceRecipientId != "one" || strings.Contains(string(body), "private-document") {
			t.Fatal("unexpected credit-note submission")
		}
		doc := decryptDocument(t, e.DeviceDeliveries[0], key)
		if string(doc["documentNumber"]) != `"private-document"` {
			t.Fatal("credit note changed")
		}
	}})
	result, err := sdk.CreditNoteService().IssueCreditNote(t.Context(), &models.IdentificationDetails{CheqiReceiptId: models.Ptr("parent")}, "parent", map[string]string{"documentNumber": "private-document"}, nil)
	if err != nil || !result.IsAccepted() || result.ParentCheqiReceiptID != "parent" {
		t.Fatalf("credit-note issuance failed: %v", err)
	}
}
