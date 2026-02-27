package gofilecrypto

import (
	"bytes"
	"io"
)

func Encrypt(data []byte, opts EncryptOptions) ([]byte, error) {
	p := normalizeProfile(opts.Profile)
	if opts.Password == "" && opts.KeyData == "" {
		return nil, newError(ErrPasswordRequired)
	}

	if opts.KeyData != "" {
		return encryptWithKeyfile(data, opts.KeyData, p, opts.Rand, opts.OnProgress)
	}
	return encryptWithPassword(data, opts.Password, p, opts.Rand, opts.OnProgress)
}

func EncryptAuto(data []byte, opts AutoEncryptOptions) ([]byte, error) {
	p := normalizeProfile(opts.Profile)
	if opts.Password == "" && opts.KeyData == "" {
		return nil, newError(ErrPasswordRequired)
	}

	threshold := opts.StreamingThreshold
	if threshold <= 0 {
		threshold = DefaultStreamingThreshold
	}
	if !opts.AutoStreaming || len(data) <= threshold {
		return Encrypt(data, EncryptOptions{
			Password:   opts.Password,
			KeyData:    opts.KeyData,
			Profile:    p,
			Rand:       opts.Rand,
			OnProgress: opts.OnProgress,
		})
	}

	var out bytes.Buffer
	err := EncryptReader(bytes.NewReader(data), &out, StreamEncryptOptions{
		Password:   opts.Password,
		KeyData:    opts.KeyData,
		ChunkSize:  opts.ChunkSize,
		TotalBytes: int64(len(data)),
		Profile:    p,
		Rand:       opts.Rand,
		OnProgress: opts.OnProgress,
	})
	if err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func Decrypt(encrypted []byte, opts DecryptOptions) ([]byte, error) {
	p := normalizeProfile(opts.Profile)
	if len(encrypted) < 1 {
		return nil, newError(ErrInvalidEncryptedData)
	}

	if opts.OnProgress != nil {
		opts.OnProgress(Progress{Phase: ProgressPhaseDecrypting, Progress: 0})
	}

	marker := encrypted[0]
	switch marker {
	case p.MarkerPassword:
		if opts.Password == "" {
			return nil, newError(ErrPasswordRequired)
		}
		return decryptWithPassword(encrypted, opts.Password, p, opts.OnProgress)
	case p.MarkerKeyfile:
		if opts.KeyData == "" {
			return nil, newError(ErrKeyfileRequired)
		}
		return decryptWithKeyfile(encrypted, opts.KeyData, p, opts.OnProgress)
	case p.MarkerPasswordStream, p.MarkerKeyfileStream:
		var out bytes.Buffer
		err := DecryptReader(bytes.NewReader(encrypted), &out, StreamDecryptOptions{
			Password:   opts.Password,
			KeyData:    opts.KeyData,
			TotalBytes: int64(len(encrypted)),
			Profile:    p,
			OnProgress: opts.OnProgress,
		})
		if err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	default:
		return nil, newError(ErrUnsupportedFormat)
	}
}

func encryptWithPassword(
	data []byte,
	password string,
	profile Profile,
	randomReader io.Reader,
	onProgress func(Progress),
) ([]byte, error) {
	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseDerivingKey, Progress: 10})
	}

	salt, err := randomBytes(randomReader, profile.SaltLength)
	if err != nil {
		return nil, wrapError(ErrEncryptionFailed, err)
	}
	iv, err := randomBytes(randomReader, profile.IVLength)
	if err != nil {
		return nil, wrapError(ErrEncryptionFailed, err)
	}

	key, err := deriveKeyFromPassword(password, salt, profile)
	if err != nil {
		return nil, wrapError(ErrEncryptionFailed, err)
	}
	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseEncrypting, Progress: 30})
	}

	ciphertext, err := encryptAESGCM(data, key, iv, profile)
	if err != nil {
		return nil, wrapError(ErrEncryptionFailed, err)
	}

	result := make([]byte, 1+profile.SaltLength+profile.IVLength+len(ciphertext))
	result[0] = profile.MarkerPassword
	copy(result[1:1+profile.SaltLength], salt)
	copy(result[1+profile.SaltLength:1+profile.SaltLength+profile.IVLength], iv)
	copy(result[1+profile.SaltLength+profile.IVLength:], ciphertext)

	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseComplete, Progress: 100, ProcessedBytes: int64(len(data)), TotalBytes: int64(len(data))})
	}

	return result, nil
}

func encryptWithKeyfile(
	data []byte,
	keyData string,
	profile Profile,
	randomReader io.Reader,
	onProgress func(Progress),
) ([]byte, error) {
	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseDerivingKey, Progress: 20})
	}

	iv, err := randomBytes(randomReader, profile.IVLength)
	if err != nil {
		return nil, wrapError(ErrEncryptionFailed, err)
	}
	key, err := importKeyFromKeyData(keyData, profile)
	if err != nil {
		return nil, wrapError(ErrInvalidKeyfile, err)
	}

	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseEncrypting, Progress: 30})
	}
	ciphertext, err := encryptAESGCM(data, key, iv, profile)
	if err != nil {
		return nil, wrapError(ErrEncryptionFailed, err)
	}

	result := make([]byte, 1+profile.IVLength+len(ciphertext))
	result[0] = profile.MarkerKeyfile
	copy(result[1:1+profile.IVLength], iv)
	copy(result[1+profile.IVLength:], ciphertext)

	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseComplete, Progress: 100, ProcessedBytes: int64(len(data)), TotalBytes: int64(len(data))})
	}

	return result, nil
}

func decryptWithPassword(
	encrypted []byte,
	password string,
	profile Profile,
	onProgress func(Progress),
) ([]byte, error) {
	min := 1 + profile.SaltLength + profile.IVLength + profile.AuthTagLength
	if len(encrypted) < min {
		return nil, newError(ErrInvalidEncryptedData)
	}
	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseDerivingKey, Progress: 10})
	}

	salt := encrypted[1 : 1+profile.SaltLength]
	iv := encrypted[1+profile.SaltLength : 1+profile.SaltLength+profile.IVLength]
	ciphertext := encrypted[1+profile.SaltLength+profile.IVLength:]

	key, err := deriveKeyFromPassword(password, salt, profile)
	if err != nil {
		return nil, wrapError(ErrDecryptionFailed, err)
	}
	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseDecrypting, Progress: 30})
	}

	plaintext, err := decryptAESGCM(ciphertext, key, iv, profile)
	if err != nil {
		return nil, newError(ErrInvalidPassword)
	}

	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseComplete, Progress: 100, ProcessedBytes: int64(len(plaintext)), TotalBytes: int64(len(plaintext))})
	}
	return plaintext, nil
}

func decryptWithKeyfile(
	encrypted []byte,
	keyData string,
	profile Profile,
	onProgress func(Progress),
) ([]byte, error) {
	min := 1 + profile.IVLength + profile.AuthTagLength
	if len(encrypted) < min {
		return nil, newError(ErrInvalidEncryptedData)
	}
	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseDecrypting, Progress: 10})
	}

	iv := encrypted[1 : 1+profile.IVLength]
	ciphertext := encrypted[1+profile.IVLength:]

	key, err := importKeyFromKeyData(keyData, profile)
	if err != nil {
		return nil, wrapError(ErrInvalidKeyfile, err)
	}
	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseDecrypting, Progress: 30})
	}

	plaintext, err := decryptAESGCM(ciphertext, key, iv, profile)
	if err != nil {
		return nil, newError(ErrInvalidKeyfile)
	}

	if onProgress != nil {
		onProgress(Progress{Phase: ProgressPhaseComplete, Progress: 100, ProcessedBytes: int64(len(plaintext)), TotalBytes: int64(len(plaintext))})
	}
	return plaintext, nil
}
