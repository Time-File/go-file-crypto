package gofilecrypto

import (
	"encoding/json"
	"testing"
	"time"
)

func TestGenerateAndParseKeyFile(t *testing.T) {
	now := time.Date(2026, 2, 27, 0, 0, 0, 0, time.UTC)
	kf, err := GenerateKeyFileWithOptions(KeyFileOptions{
		Rand: newStaticReader("000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"),
		Now:  func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("generate keyfile failed: %v", err)
	}

	if kf.Version != 1 {
		t.Fatalf("version mismatch: %d", kf.Version)
	}
	if kf.Algorithm != "AES-256-GCM" {
		t.Fatalf("algorithm mismatch: %s", kf.Algorithm)
	}

	raw, err := json.Marshal(kf)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	parsed, err := ParseKeyFile(raw, Profile{})
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if parsed.Key != kf.Key {
		t.Fatalf("key mismatch")
	}
}

func TestParseKeyFileInvalid(t *testing.T) {
	invalid := []byte(`{"version":2,"algorithm":"AES-256-GCM","key":"abc","createdAt":"x"}`)
	_, err := ParseKeyFile(invalid, Profile{})
	if !IsCryptoErrorCode(err, ErrInvalidKeyfile) {
		t.Fatalf("expected INVALID_KEYFILE, got %v", err)
	}
}

func TestComputeKeyFileHash(t *testing.T) {
	hash, err := ComputeKeyFileHash("AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=")
	if err != nil {
		t.Fatalf("hash failed: %v", err)
	}
	// SHA-256 of bytes 0x00..0x1f
	const expected = "630dcd2966c4336691125448bbb25b4ff412a49c732db2c8abc1b8581bd710dd"
	if hash != expected {
		t.Fatalf("hash mismatch: %s", hash)
	}
}
