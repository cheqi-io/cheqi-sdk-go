// Package download prepares and opens locally encrypted receipt downloads.
package download

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/cheqi-io/cheqi-sdk-go/config"
	"github.com/cheqi-io/cheqi-sdk-go/internal/cryptoutil"
	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/google/uuid"
)

type Service struct{}
type Link struct {
	DownloadID string `json:"downloadId"`
	ContentKey string `json:"contentKey"`
	URL        string `json:"url"`
}

func (l Link) String() string { return "DownloadLink{downloadId=" + l.DownloadID + "}" }

type PreparedReceiptDownload struct {
	DownloadURL   string                              `json:"downloadUrl"`
	UploadRequest models.ClientReceiptDownloadRequest `json:"uploadRequest"`
}

func (d PreparedReceiptDownload) String() string {
	return "PreparedReceiptDownload{downloadId=" + d.UploadRequest.DownloadId + "}"
}
func (s Service) GenerateDownloadLinkForEnvironment(env config.Environment) (*Link, error) {
	return s.GenerateDownloadLink(env.ReceiptDownloadBaseURL())
}

func (Service) BuildDownloadURL(base, id, key string) string {
	return strings.TrimRight(base, "/") + "/" + id + "#" + key
}
func (s Service) GenerateDownloadLink(base string) (*Link, error) {
	if strings.TrimSpace(base) == "" {
		return nil, errors.New("receipt download base URL is required")
	}
	var id [16]byte
	var key [32]byte
	rand.Read(id[:])
	rand.Read(key[:])
	link := Link{DownloadID: base64.RawURLEncoding.EncodeToString(id[:]), ContentKey: base64.RawURLEncoding.EncodeToString(key[:])}
	link.URL = s.BuildDownloadURL(base, link.DownloadID, link.ContentKey)
	return &link, nil
}

var idPattern = regexp.MustCompile("^[A-Za-z0-9_-]{22,64}$")

func (Service) ParseDownloadURL(raw string) (*Link, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, errors.New("invalid download URL")
	}
	id := u.Path[strings.LastIndex(u.Path, "/")+1:]
	if !idPattern.MatchString(id) {
		return nil, errors.New("invalid download ID")
	}
	if _, err := contentKey(u.Fragment); err != nil {
		return nil, err
	}
	return &Link{id, u.Fragment, raw}, nil
}
func contentKey(encoded string) ([]byte, error) {
	key, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(key) != 32 {
		return nil, errors.New("invalid AES-256 download key")
	}
	return key, nil
}
func (Service) EncryptDownloadEnvelope(envelope *models.ReceiptEnvelope, encoded string) (string, error) {
	if envelope == nil {
		return "", errors.New("receipt envelope is required")
	}
	key, err := contentKey(encoded)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(envelope)
	if err != nil {
		return "", err
	}
	return cryptoutil.Encrypt(data, key)
}
func (Service) DecryptDownloadEnvelope(ciphertext, encoded string) (*models.ReceiptEnvelope, error) {
	key, err := contentKey(encoded)
	if err != nil {
		return nil, err
	}
	data, err := cryptoutil.Decrypt(ciphertext, key)
	if err != nil {
		return nil, err
	}
	var envelope models.ReceiptEnvelope
	if err = json.Unmarshal([]byte(data), &envelope); err != nil {
		return nil, err
	}
	return &envelope, nil
}

// Prepare creates a version 2 download for definitive receipt or credit-note documents.
func (s Service) Prepare(base, version string, docs map[string]models.ReceiptEnvelopeDocument, hash *string) (*PreparedReceiptDownload, error) {
	link, err := s.GenerateDownloadLink(base)
	if err != nil {
		return nil, err
	}
	envelope := models.ReceiptEnvelope{EnvelopeVersion: 2, CheqiReceiptId: link.DownloadID, ReceiptUuid: uuid.New(), ReceiptGeneratorVersion: version, Documents: docs}
	ciphertext, err := s.EncryptDownloadEnvelope(&envelope, link.ContentKey)
	if err != nil {
		return nil, err
	}
	return &PreparedReceiptDownload{DownloadURL: link.URL, UploadRequest: models.ClientReceiptDownloadRequest{DownloadId: link.DownloadID, Ciphertext: ciphertext, TemplateHash: hash}}, nil
}
