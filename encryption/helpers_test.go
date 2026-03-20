package encryption

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"hash"
)

func newSHA256() hash.Hash {
	return sha256.New()
}

func newAESCipher(key []byte) (cipher.Block, error) {
	return aes.NewCipher(key)
}

func newGCM(block cipher.Block) (cipher.AEAD, error) {
	return cipher.NewGCM(block)
}
