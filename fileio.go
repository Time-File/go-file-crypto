package gofilecrypto

import (
	"bytes"
	"io"
	"os"
)

// EncryptFileStream writes streaming format (0x11 or 0x12) to dstPath.
func EncryptFileStream(srcPath, dstPath string, opts StreamEncryptOptions) error {
	in, err := os.Open(srcPath)
	if err != nil {
		return wrapError(ErrInvalidInput, err)
	}
	defer in.Close()

	info, err := in.Stat()
	if err == nil && opts.TotalBytes == 0 {
		opts.TotalBytes = info.Size()
	}

	out, err := os.Create(dstPath)
	if err != nil {
		return wrapError(ErrInvalidInput, err)
	}
	defer out.Close()

	if err := EncryptReader(in, out, opts); err != nil {
		return err
	}
	return nil
}

// DecryptFile auto-detects non-streaming and streaming formats.
func DecryptFile(srcPath, dstPath string, opts DecryptOptions) error {
	in, err := os.Open(srcPath)
	if err != nil {
		return wrapError(ErrInvalidInput, err)
	}
	defer in.Close()

	info, err := in.Stat()

	out, err := os.Create(dstPath)
	if err != nil {
		return wrapError(ErrInvalidInput, err)
	}
	defer out.Close()

	// Read marker first.
	var marker [1]byte
	if _, err := io.ReadFull(in, marker[:]); err != nil {
		return wrapError(ErrInvalidEncryptedData, err)
	}

	p := normalizeProfile(opts.Profile)
	switch marker[0] {
	case p.MarkerPassword, p.MarkerKeyfile:
		rest, err := io.ReadAll(in)
		if err != nil {
			return wrapError(ErrInvalidEncryptedData, err)
		}
		payload := append([]byte{marker[0]}, rest...)

		plaintext, err := Decrypt(payload, opts)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, bytes.NewReader(plaintext)); err != nil {
			return wrapError(ErrDecryptionFailed, err)
		}
		return nil
	case p.MarkerPasswordStream, p.MarkerKeyfileStream:
		streamOpts := StreamDecryptOptions{
			Password:   opts.Password,
			KeyData:    opts.KeyData,
			Profile:    opts.Profile,
			OnProgress: opts.OnProgress,
		}
		if info != nil {
			streamOpts.TotalBytes = info.Size()
		}
		reader := io.MultiReader(bytes.NewReader(marker[:]), in)
		return DecryptReader(reader, out, streamOpts)
	default:
		return newError(ErrUnsupportedFormat)
	}
}
