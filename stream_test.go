package gofilecrypto

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestEncryptDecryptStreamPasswordRoundTrip(t *testing.T) {
	input := []byte("abcdefghijklmnopqrstuvwxyz0123456789")
	var encrypted bytes.Buffer

	err := EncryptReader(bytes.NewReader(input), &encrypted, StreamEncryptOptions{
		Password:  "stream-secret",
		ChunkSize: 8,
	})
	if err != nil {
		t.Fatalf("stream encrypt failed: %v", err)
	}

	if encrypted.Len() <= streamHeaderSizePassword {
		t.Fatalf("stream output too short")
	}
	if encrypted.Bytes()[0] != EncryptionMarkerPasswordStream {
		t.Fatalf("unexpected stream marker: %x", encrypted.Bytes()[0])
	}

	var decrypted bytes.Buffer
	err = DecryptReader(bytes.NewReader(encrypted.Bytes()), &decrypted, StreamDecryptOptions{
		Password: "stream-secret",
	})
	if err != nil {
		t.Fatalf("stream decrypt failed: %v", err)
	}
	if !bytes.Equal(decrypted.Bytes(), input) {
		t.Fatalf("roundtrip mismatch")
	}
}

func TestEncryptDecryptStreamKeyfileRoundTrip(t *testing.T) {
	input := []byte("hello-keyfile-stream")
	keyData := "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="
	var encrypted bytes.Buffer

	err := EncryptReader(bytes.NewReader(input), &encrypted, StreamEncryptOptions{
		KeyData:   keyData,
		ChunkSize: 5,
	})
	if err != nil {
		t.Fatalf("stream encrypt failed: %v", err)
	}
	if encrypted.Bytes()[0] != EncryptionMarkerKeyfileStream {
		t.Fatalf("unexpected marker: %x", encrypted.Bytes()[0])
	}

	var decrypted bytes.Buffer
	err = DecryptReader(bytes.NewReader(encrypted.Bytes()), &decrypted, StreamDecryptOptions{
		KeyData: keyData,
	})
	if err != nil {
		t.Fatalf("stream decrypt failed: %v", err)
	}
	if !bytes.Equal(decrypted.Bytes(), input) {
		t.Fatalf("roundtrip mismatch")
	}
}

func TestStreamHeaderDeterministic(t *testing.T) {
	input := []byte("1234567890ABCDEF")
	saltHex := "00112233445566778899aabbccddeeff"
	baseIVHex := "0a0b0c0d0e0f101112131415"
	rng := newStaticReader(saltHex, baseIVHex)

	var encrypted bytes.Buffer
	err := EncryptReader(bytes.NewReader(input), &encrypted, StreamEncryptOptions{
		Password:  "pw",
		ChunkSize: 8,
		Rand:      rng,
	})
	if err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	out := encrypted.Bytes()
	if out[0] != EncryptionMarkerPasswordStream {
		t.Fatalf("marker mismatch")
	}
	if out[1] != StreamFormatVersion {
		t.Fatalf("version mismatch")
	}

	gotChunkSize := binary.LittleEndian.Uint32(out[2:6])
	if gotChunkSize != 8 {
		t.Fatalf("chunk size mismatch: %d", gotChunkSize)
	}

	gotSalt := out[6:22]
	gotBaseIV := out[22:34]
	if !bytes.Equal(gotSalt, mustHex(t, saltHex)) {
		t.Fatalf("salt mismatch")
	}
	if !bytes.Equal(gotBaseIV, mustHex(t, baseIVHex)) {
		t.Fatalf("base iv mismatch")
	}
}

func TestStreamWrongPasswordReturnsInvalidPassword(t *testing.T) {
	input := []byte("hello stream")
	var encrypted bytes.Buffer

	if err := EncryptReader(bytes.NewReader(input), &encrypted, StreamEncryptOptions{
		Password:  "correct",
		ChunkSize: 4,
	}); err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	var decrypted bytes.Buffer
	err := DecryptReader(bytes.NewReader(encrypted.Bytes()), &decrypted, StreamDecryptOptions{
		Password: "wrong",
	})
	if !IsCryptoErrorCode(err, ErrInvalidPassword) {
		t.Fatalf("expected INVALID_PASSWORD, got %v", err)
	}
}

func TestStreamCorruptedSecondChunkReturnsDecryptionFailed(t *testing.T) {
	input := []byte("1234567890ABCDEFGHIJ")
	var encrypted bytes.Buffer

	if err := EncryptReader(bytes.NewReader(input), &encrypted, StreamEncryptOptions{
		Password:  "correct",
		ChunkSize: 5,
	}); err != nil {
		t.Fatalf("encrypt failed: %v", err)
	}

	data := encrypted.Bytes()
	header := streamHeaderSizePassword
	if len(data) <= header+4 {
		t.Fatalf("ciphertext too short")
	}

	firstLen := int(binary.LittleEndian.Uint32(data[header : header+4]))
	secondLenOffset := header + 4 + firstLen
	if len(data) < secondLenOffset+4 {
		t.Fatalf("missing second chunk")
	}
	secondLen := int(binary.LittleEndian.Uint32(data[secondLenOffset : secondLenOffset+4]))
	secondCipherStart := secondLenOffset + 4
	if len(data) < secondCipherStart+secondLen {
		t.Fatalf("truncated second chunk")
	}

	// Corrupt one byte in second chunk ciphertext/tag.
	data[secondCipherStart] ^= 0xff

	var decrypted bytes.Buffer
	err := DecryptReader(bytes.NewReader(data), &decrypted, StreamDecryptOptions{
		Password: "correct",
	})
	if !IsCryptoErrorCode(err, ErrDecryptionFailed) {
		t.Fatalf("expected DECRYPTION_FAILED, got %v", err)
	}
}
