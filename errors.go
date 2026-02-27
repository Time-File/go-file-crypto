package gofilecrypto

import (
	"errors"
	"fmt"
)

type ErrorCode string

const (
	ErrInvalidInput         ErrorCode = "INVALID_INPUT"
	ErrPasswordRequired     ErrorCode = "PASSWORD_REQUIRED"
	ErrKeyfileRequired      ErrorCode = "KEYFILE_REQUIRED"
	ErrInvalidPassword      ErrorCode = "INVALID_PASSWORD"
	ErrInvalidKeyfile       ErrorCode = "INVALID_KEYFILE"
	ErrInvalidEncryptedData ErrorCode = "INVALID_ENCRYPTED_DATA"
	ErrEncryptionFailed     ErrorCode = "ENCRYPTION_FAILED"
	ErrDecryptionFailed     ErrorCode = "DECRYPTION_FAILED"
	ErrUnsupportedFormat    ErrorCode = "UNSUPPORTED_FORMAT"
)

var errorMessages = map[ErrorCode]string{
	ErrInvalidInput:         "input is invalid",
	ErrPasswordRequired:     "password or keyfile is required",
	ErrKeyfileRequired:      "keyfile is required",
	ErrInvalidPassword:      "invalid password",
	ErrInvalidKeyfile:       "invalid keyfile",
	ErrInvalidEncryptedData: "invalid encrypted data",
	ErrEncryptionFailed:     "encryption failed",
	ErrDecryptionFailed:     "decryption failed",
	ErrUnsupportedFormat:    "unsupported format",
}

type CryptoError struct {
	Code ErrorCode
	Err  error
}

func (e *CryptoError) Error() string {
	msg := errorMessages[e.Code]
	if e.Err == nil {
		return msg
	}
	return fmt.Sprintf("%s: %v", msg, e.Err)
}

func (e *CryptoError) Unwrap() error {
	return e.Err
}

func IsCryptoErrorCode(err error, code ErrorCode) bool {
	var ce *CryptoError
	if !errors.As(err, &ce) {
		return false
	}
	return ce.Code == code
}

func wrapError(code ErrorCode, err error) error {
	return &CryptoError{Code: code, Err: err}
}

func newError(code ErrorCode) error {
	return &CryptoError{Code: code}
}
