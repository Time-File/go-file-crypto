package gofilecrypto

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

const keyFileAlgorithm = "AES-256-GCM"

type KeyFileOptions struct {
	Profile Profile
	Rand    io.Reader
	Now     func() time.Time
}

func GenerateKeyData() (string, error) {
	return GenerateKeyDataWithOptions(KeyFileOptions{})
}

func GenerateKeyDataWithOptions(opts KeyFileOptions) (string, error) {
	p := normalizeProfile(opts.Profile)
	key, err := randomBytes(opts.Rand, p.KeyLengthBytes)
	if err != nil {
		return "", wrapError(ErrEncryptionFailed, err)
	}
	return base64.StdEncoding.EncodeToString(key), nil
}

func GenerateKeyFile() (KeyFile, error) {
	return GenerateKeyFileWithOptions(KeyFileOptions{})
}

func GenerateKeyFileWithOptions(opts KeyFileOptions) (KeyFile, error) {
	keyData, err := GenerateKeyDataWithOptions(opts)
	if err != nil {
		return KeyFile{}, err
	}

	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	return KeyFile{
		Version:   1,
		Algorithm: keyFileAlgorithm,
		Key:       keyData,
		CreatedAt: nowFn().UTC().Format(time.RFC3339Nano),
	}, nil
}

func ParseKeyFile(content []byte, profile Profile) (KeyFile, error) {
	var parsed KeyFile
	if err := json.Unmarshal(content, &parsed); err != nil {
		return KeyFile{}, wrapError(ErrInvalidKeyfile, err)
	}
	if err := validateKeyFile(parsed, normalizeProfile(profile)); err != nil {
		return KeyFile{}, wrapError(ErrInvalidKeyfile, err)
	}
	return parsed, nil
}

func ComputeKeyFileHash(keyData string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(keyData)
	if err != nil {
		return "", wrapError(ErrInvalidKeyfile, err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func validateKeyFile(kf KeyFile, profile Profile) error {
	if kf.Version != 1 {
		return fmt.Errorf("unsupported keyfile version %d", kf.Version)
	}
	if kf.Algorithm != keyFileAlgorithm {
		return fmt.Errorf("unsupported keyfile algorithm %q", kf.Algorithm)
	}
	if kf.Key == "" {
		return fmt.Errorf("empty key")
	}

	raw, err := base64.StdEncoding.DecodeString(kf.Key)
	if err != nil {
		return fmt.Errorf("invalid key encoding: %w", err)
	}
	if len(raw) != profile.KeyLengthBytes {
		return fmt.Errorf("invalid key length %d", len(raw))
	}
	return nil
}
