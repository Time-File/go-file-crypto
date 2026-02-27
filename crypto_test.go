package gofilecrypto

import (
	"bytes"
	"testing"
)

func TestEncryptDecryptPasswordRoundTrip(t *testing.T) {
	plaintext := []byte("hello browser-compatible world")

	encrypted, err := Encrypt(plaintext, EncryptOptions{Password: "secret"})
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	if len(encrypted) < minEncryptedSizePassword {
		t.Fatalf("encrypted payload too short: %d", len(encrypted))
	}
	if encrypted[0] != EncryptionMarkerPassword {
		t.Fatalf("unexpected marker: %x", encrypted[0])
	}

	decrypted, err := Decrypt(encrypted, DecryptOptions{Password: "secret"})
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("plaintext mismatch")
	}
}

func TestEncryptDecryptKeyfileRoundTrip(t *testing.T) {
	plaintext := []byte("hello keyfile mode")
	keyData := "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

	encrypted, err := Encrypt(plaintext, EncryptOptions{KeyData: keyData})
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}
	if len(encrypted) < minEncryptedSizeKeyfile {
		t.Fatalf("encrypted payload too short: %d", len(encrypted))
	}
	if encrypted[0] != EncryptionMarkerKeyfile {
		t.Fatalf("unexpected marker: %x", encrypted[0])
	}

	decrypted, err := Decrypt(encrypted, DecryptOptions{KeyData: keyData})
	if err != nil {
		t.Fatalf("decrypt failed: %v", err)
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("plaintext mismatch")
	}
}

func TestEncryptPasswordDeterministicLayout(t *testing.T) {
	plaintext := []byte("abc")
	saltHex := "00112233445566778899aabbccddeeff"
	ivHex := "0102030405060708090a0b0c"
	reader := newStaticReader(saltHex, ivHex)

	encrypted, err := Encrypt(plaintext, EncryptOptions{
		Password: "pw",
		Rand:     reader,
	})
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	if encrypted[0] != EncryptionMarkerPassword {
		t.Fatalf("unexpected marker: %x", encrypted[0])
	}
	salt := encrypted[1 : 1+SaltLength]
	iv := encrypted[1+SaltLength : 1+SaltLength+IVLength]
	if !bytes.Equal(salt, mustHex(t, saltHex)) {
		t.Fatalf("salt mismatch")
	}
	if !bytes.Equal(iv, mustHex(t, ivHex)) {
		t.Fatalf("iv mismatch")
	}
}

func TestDetectAndIsEncrypted(t *testing.T) {
	passwordData := []byte{EncryptionMarkerPassword}
	keyfileData := []byte{EncryptionMarkerKeyfile}
	streamPwdData := make([]byte, streamHeaderSizePassword)
	streamPwdData[0] = EncryptionMarkerPasswordStream
	streamKeyData := make([]byte, streamHeaderSizeKeyfile)
	streamKeyData[0] = EncryptionMarkerKeyfileStream

	if got := DetectEncryptionType(passwordData, Profile{}); got != EncryptionTypePassword {
		t.Fatalf("unexpected type: %s", got)
	}
	if got := DetectEncryptionType(keyfileData, Profile{}); got != EncryptionTypeKeyfile {
		t.Fatalf("unexpected type: %s", got)
	}
	if got := DetectEncryptionType(streamPwdData, Profile{}); got != EncryptionTypePasswordStream {
		t.Fatalf("unexpected type: %s", got)
	}
	if got := DetectEncryptionType(streamKeyData, Profile{}); got != EncryptionTypeKeyfileStream {
		t.Fatalf("unexpected type: %s", got)
	}

	if IsEncryptedData([]byte{0xff}, Profile{}) {
		t.Fatalf("unknown data should not be recognized")
	}
}

func TestDecryptWrongPasswordReturnsInvalidPassword(t *testing.T) {
	encrypted, err := Encrypt([]byte("hello"), EncryptOptions{Password: "correct"})
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	_, err = Decrypt(encrypted, DecryptOptions{Password: "wrong"})
	if !IsCryptoErrorCode(err, ErrInvalidPassword) {
		t.Fatalf("expected INVALID_PASSWORD, got %v", err)
	}
}
