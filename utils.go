package gofilecrypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"

	"crypto/pbkdf2"
)

func randomBytes(reader io.Reader, n int) ([]byte, error) {
	if n <= 0 {
		return nil, fmt.Errorf("invalid length")
	}
	if reader == nil {
		reader = rand.Reader
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(reader, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func deriveKeyFromPassword(password string, salt []byte, profile Profile) ([]byte, error) {
	key, err := pbkdf2.Key(sha256.New, password, salt, profile.PBKDF2Iterations, profile.KeyLengthBytes)
	if err != nil {
		return nil, err
	}
	return key, nil
}

func importKeyFromKeyData(keyData string, profile Profile) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(keyData)
	if err != nil {
		return nil, err
	}
	if len(raw) != profile.KeyLengthBytes {
		return nil, fmt.Errorf("invalid key length %d", len(raw))
	}
	return raw, nil
}

func encryptAESGCM(plaintext, key, iv []byte, profile Profile) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	var gcm cipher.AEAD
	if profile.AuthTagLength == AuthTagLength {
		gcm, err = cipher.NewGCM(block)
	} else {
		gcm, err = cipher.NewGCMWithTagSize(block, profile.AuthTagLength)
	}
	if err != nil {
		return nil, err
	}

	return gcm.Seal(nil, iv, plaintext, nil), nil
}

func decryptAESGCM(ciphertext, key, iv []byte, profile Profile) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	var gcm cipher.AEAD
	if profile.AuthTagLength == AuthTagLength {
		gcm, err = cipher.NewGCM(block)
	} else {
		gcm, err = cipher.NewGCMWithTagSize(block, profile.AuthTagLength)
	}
	if err != nil {
		return nil, err
	}

	return gcm.Open(nil, iv, ciphertext, nil)
}

func deriveChunkIV(baseIV []byte, chunkIndex uint32) ([]byte, error) {
	if len(baseIV) < 4 {
		return nil, fmt.Errorf("base iv too short")
	}

	iv := make([]byte, len(baseIV))
	copy(iv, baseIV)

	start := len(iv) - 4
	current := binary.LittleEndian.Uint32(iv[start:])
	binary.LittleEndian.PutUint32(iv[start:], current^chunkIndex)
	return iv, nil
}

func progressPercent(processed, total int64) int {
	if total <= 0 {
		return 0
	}
	if processed <= 0 {
		return 0
	}
	if processed >= total {
		return 100
	}
	return int((processed * 100) / total)
}
