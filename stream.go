package gofilecrypto

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

func EncryptStreamBytes(data []byte, opts StreamEncryptOptions) ([]byte, error) {
	var out bytes.Buffer
	if err := EncryptReader(bytes.NewReader(data), &out, opts); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func DecryptStreamBytes(data []byte, opts StreamDecryptOptions) ([]byte, error) {
	var out bytes.Buffer
	if err := DecryptReader(bytes.NewReader(data), &out, opts); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func EncryptReader(r io.Reader, w io.Writer, opts StreamEncryptOptions) error {
	p := normalizeProfile(opts.Profile)
	if opts.Password == "" && opts.KeyData == "" {
		return newError(ErrPasswordRequired)
	}

	chunkSize := opts.ChunkSize
	if chunkSize <= 0 {
		chunkSize = p.DefaultChunkSize
	}
	if chunkSize <= 0 {
		return wrapError(ErrInvalidInput, fmt.Errorf("invalid chunk size"))
	}
	if uint64(chunkSize) > uint64(^uint32(0)) {
		return wrapError(ErrInvalidInput, fmt.Errorf("chunk size too large"))
	}

	isPasswordMode := opts.KeyData == ""
	var (
		salt []byte
		key  []byte
		err  error
	)

	if opts.OnProgress != nil {
		opts.OnProgress(Progress{
			Phase:          ProgressPhaseDerivingKey,
			Progress:       0,
			ProcessedBytes: 0,
			TotalBytes:     opts.TotalBytes,
			ProcessedChunk: 0,
		})
	}

	if isPasswordMode {
		salt, err = randomBytes(opts.Rand, p.SaltLength)
		if err != nil {
			return wrapError(ErrEncryptionFailed, err)
		}
		key, err = deriveKeyFromPassword(opts.Password, salt, p)
		if err != nil {
			return wrapError(ErrEncryptionFailed, err)
		}
	} else {
		key, err = importKeyFromKeyData(opts.KeyData, p)
		if err != nil {
			return wrapError(ErrInvalidKeyfile, err)
		}
	}

	baseIV, err := randomBytes(opts.Rand, p.IVLength)
	if err != nil {
		return wrapError(ErrEncryptionFailed, err)
	}

	header := createStreamHeader(isPasswordMode, uint32(chunkSize), salt, baseIV, p)
	if _, err := w.Write(header); err != nil {
		return wrapError(ErrEncryptionFailed, err)
	}

	buf := make([]byte, chunkSize)
	var chunkIndex uint32
	var processedBytes int64

	for {
		n, readErr := io.ReadFull(r, buf)
		if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
			return wrapError(ErrEncryptionFailed, readErr)
		}
		if n > 0 {
			chunk := buf[:n]

			iv, err := deriveChunkIV(baseIV, chunkIndex)
			if err != nil {
				return wrapError(ErrEncryptionFailed, err)
			}
			encryptedChunk, err := encryptAESGCM(chunk, key, iv, p)
			if err != nil {
				return wrapError(ErrEncryptionFailed, err)
			}

			var lenBuf [4]byte
			binary.LittleEndian.PutUint32(lenBuf[:], uint32(len(encryptedChunk)))
			if _, err := w.Write(lenBuf[:]); err != nil {
				return wrapError(ErrEncryptionFailed, err)
			}
			if _, err := w.Write(encryptedChunk); err != nil {
				return wrapError(ErrEncryptionFailed, err)
			}

			processedBytes += int64(len(chunk))
			chunkIndex++
			if opts.OnProgress != nil {
				opts.OnProgress(Progress{
					Phase:          ProgressPhaseEncrypting,
					Progress:       progressPercent(processedBytes, opts.TotalBytes),
					ProcessedBytes: processedBytes,
					TotalBytes:     opts.TotalBytes,
					ProcessedChunk: int(chunkIndex),
				})
			}
		}

		if errors.Is(readErr, io.EOF) || errors.Is(readErr, io.ErrUnexpectedEOF) {
			break
		}
	}

	if opts.OnProgress != nil {
		opts.OnProgress(Progress{
			Phase:          ProgressPhaseComplete,
			Progress:       100,
			ProcessedBytes: processedBytes,
			TotalBytes:     opts.TotalBytes,
			ProcessedChunk: int(chunkIndex),
		})
	}

	return nil
}

func DecryptReader(r io.Reader, w io.Writer, opts StreamDecryptOptions) error {
	p := normalizeProfile(opts.Profile)

	var marker [1]byte
	if _, err := io.ReadFull(r, marker[:]); err != nil {
		if errors.Is(err, io.EOF) {
			return newError(ErrInvalidEncryptedData)
		}
		return wrapError(ErrInvalidEncryptedData, err)
	}

	headerSize := 0
	isPasswordMode := false
	switch marker[0] {
	case p.MarkerPasswordStream:
		headerSize = 1 + 1 + 4 + p.SaltLength + p.IVLength
		isPasswordMode = true
	case p.MarkerKeyfileStream:
		headerSize = 1 + 1 + 4 + p.IVLength
		isPasswordMode = false
	default:
		return newError(ErrUnsupportedFormat)
	}

	header := make([]byte, headerSize)
	header[0] = marker[0]
	if _, err := io.ReadFull(r, header[1:]); err != nil {
		return wrapError(ErrInvalidEncryptedData, err)
	}

	parsed, err := parseStreamHeader(header, p)
	if err != nil {
		return err
	}
	isPasswordMode = parsed.isPassword

	if isPasswordMode && opts.Password == "" {
		return newError(ErrPasswordRequired)
	}
	if !isPasswordMode && opts.KeyData == "" {
		return newError(ErrKeyfileRequired)
	}

	if opts.OnProgress != nil {
		opts.OnProgress(Progress{
			Phase:          ProgressPhaseDerivingKey,
			Progress:       0,
			ProcessedBytes: 0,
			TotalBytes:     opts.TotalBytes,
			ProcessedChunk: 0,
		})
	}

	var key []byte
	if isPasswordMode {
		key, err = deriveKeyFromPassword(opts.Password, parsed.salt, p)
		if err != nil {
			return wrapError(ErrDecryptionFailed, err)
		}
	} else {
		key, err = importKeyFromKeyData(opts.KeyData, p)
		if err != nil {
			return wrapError(ErrInvalidKeyfile, err)
		}
	}

	var (
		chunkIndex     uint32
		processedBytes int64
	)
	var lenBuf [4]byte
	for {
		_, err := io.ReadFull(r, lenBuf[:])
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			if errors.Is(err, io.ErrUnexpectedEOF) {
				return newError(ErrInvalidEncryptedData)
			}
			return wrapError(ErrDecryptionFailed, err)
		}

		encryptedChunkLen := binary.LittleEndian.Uint32(lenBuf[:])
		if encryptedChunkLen < uint32(p.AuthTagLength) {
			return newError(ErrInvalidEncryptedData)
		}

		encryptedChunk := make([]byte, encryptedChunkLen)
		if _, err := io.ReadFull(r, encryptedChunk); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				return newError(ErrInvalidEncryptedData)
			}
			return wrapError(ErrDecryptionFailed, err)
		}

		iv, err := deriveChunkIV(parsed.baseIV, chunkIndex)
		if err != nil {
			return wrapError(ErrDecryptionFailed, err)
		}
		plaintext, err := decryptAESGCM(encryptedChunk, key, iv, p)
		if err != nil {
			if chunkIndex == 0 {
				if isPasswordMode {
					return newError(ErrInvalidPassword)
				}
				return newError(ErrInvalidKeyfile)
			}
			return newError(ErrDecryptionFailed)
		}

		if _, err := w.Write(plaintext); err != nil {
			return wrapError(ErrDecryptionFailed, err)
		}

		processedBytes += int64(len(plaintext))
		chunkIndex++

		if opts.OnProgress != nil {
			opts.OnProgress(Progress{
				Phase:          ProgressPhaseDecrypting,
				Progress:       progressPercent(processedBytes, opts.TotalBytes),
				ProcessedBytes: processedBytes,
				TotalBytes:     opts.TotalBytes,
				ProcessedChunk: int(chunkIndex),
			})
		}
	}

	if opts.OnProgress != nil {
		opts.OnProgress(Progress{
			Phase:          ProgressPhaseComplete,
			Progress:       100,
			ProcessedBytes: processedBytes,
			TotalBytes:     opts.TotalBytes,
			ProcessedChunk: int(chunkIndex),
		})
	}

	return nil
}

type streamHeader struct {
	isPassword bool
	version    byte
	chunkSize  uint32
	salt       []byte
	baseIV     []byte
}

func createStreamHeader(
	isPassword bool,
	chunkSize uint32,
	salt []byte,
	baseIV []byte,
	profile Profile,
) []byte {
	if isPassword {
		header := make([]byte, 1+1+4+profile.SaltLength+profile.IVLength)
		header[0] = profile.MarkerPasswordStream
		header[1] = profile.StreamVersion
		binary.LittleEndian.PutUint32(header[2:6], chunkSize)
		copy(header[6:6+profile.SaltLength], salt)
		copy(header[6+profile.SaltLength:], baseIV)
		return header
	}

	header := make([]byte, 1+1+4+profile.IVLength)
	header[0] = profile.MarkerKeyfileStream
	header[1] = profile.StreamVersion
	binary.LittleEndian.PutUint32(header[2:6], chunkSize)
	copy(header[6:], baseIV)
	return header
}

func parseStreamHeader(data []byte, profile Profile) (streamHeader, error) {
	if len(data) < 2 {
		return streamHeader{}, newError(ErrInvalidEncryptedData)
	}

	marker := data[0]
	isPassword := marker == profile.MarkerPasswordStream
	if !isPassword && marker != profile.MarkerKeyfileStream {
		return streamHeader{}, newError(ErrUnsupportedFormat)
	}

	if data[1] != profile.StreamVersion {
		return streamHeader{}, newError(ErrUnsupportedFormat)
	}

	if isPassword {
		expected := 1 + 1 + 4 + profile.SaltLength + profile.IVLength
		if len(data) < expected {
			return streamHeader{}, newError(ErrInvalidEncryptedData)
		}

		chunkSize := binary.LittleEndian.Uint32(data[2:6])
		salt := make([]byte, profile.SaltLength)
		copy(salt, data[6:6+profile.SaltLength])
		baseIV := make([]byte, profile.IVLength)
		copy(baseIV, data[6+profile.SaltLength:expected])

		return streamHeader{
			isPassword: true,
			version:    data[1],
			chunkSize:  chunkSize,
			salt:       salt,
			baseIV:     baseIV,
		}, nil
	}

	expected := 1 + 1 + 4 + profile.IVLength
	if len(data) < expected {
		return streamHeader{}, newError(ErrInvalidEncryptedData)
	}
	chunkSize := binary.LittleEndian.Uint32(data[2:6])
	baseIV := make([]byte, profile.IVLength)
	copy(baseIV, data[6:expected])

	return streamHeader{
		isPassword: false,
		version:    data[1],
		chunkSize:  chunkSize,
		baseIV:     baseIV,
	}, nil
}
