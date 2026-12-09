package cryptoutil

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
)

func gcm(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// Encrypt returns standard base64 of the random 12-byte nonce, ciphertext and tag.
func Encrypt(plaintext, key []byte) (string, error) {
	aead, err := gcm(key)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(aead.Seal(nil, nil, plaintext, nil)), nil
}

func Decrypt(ciphertext string, key []byte) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	aead, err := gcm(key)
	if err != nil {
		return "", err
	}
	if len(data) < aead.Overhead() {
		return "", fmt.Errorf("encrypted data too short")
	}
	plaintext, err := aead.Open(nil, nil, data, nil)
	return string(plaintext), err
}
