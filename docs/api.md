# API Reference

Quick reference for all exported functions and types.

For detailed documentation with examples, see the individual module pages:
- [Encryption & Decryption](./encryption.md)
- [Streaming](./streaming.md)
- [Keyfile Management](./keyfile.md)
- [Type Detection](./detection.md)
- [Error Handling](./errors.md)

---

## Package

```go
import filecrypto "github.com/Time-File/go-file-crypto"
```

---

## Types

### Options

| Type | Description |
|------|-------------|
| `EncryptOptions` | Standard encryption options (Password, KeyData, Profile, Rand, OnProgress) |
| `DecryptOptions` | Standard decryption options (Password, KeyData, Profile, OnProgress) |
| `StreamEncryptOptions` | Streaming encryption options (+ ChunkSize, TotalBytes) |
| `StreamDecryptOptions` | Streaming decryption options (+ TotalBytes) |
| `AutoEncryptOptions` | Auto-switching options (+ AutoStreaming, StreamingThreshold, ChunkSize) |

### Data Types

| Type | Description |
|------|-------------|
| `EncryptionType` | `string` - `"password"`, `"keyfile"`, `"password-stream"`, `"keyfile-stream"`, `"unknown"` |
| `ProgressPhase` | `string` - `"deriving_key"`, `"encrypting"`, `"decrypting"`, `"complete"` |
| `Progress` | Progress callback data (Phase, Progress, ProcessedBytes, TotalBytes, ProcessedChunk) |
| `KeyFile` | Keyfile structure (Version, Algorithm, Key, CreatedAt) |
| `Profile` | Cryptographic profile configuration |
| `CryptoError` | Typed error with Code and wrapped Err |
| `ErrorCode` | `string` - Error code constant |

---

## Functions

### Standard Encryption / Decryption

| Function | Signature |
|----------|-----------|
| `Encrypt` | `(data []byte, opts EncryptOptions) ([]byte, error)` |
| `Decrypt` | `(encrypted []byte, opts DecryptOptions) ([]byte, error)` |
| `EncryptAuto` | `(data []byte, opts AutoEncryptOptions) ([]byte, error)` |

### Streaming

| Function | Signature |
|----------|-----------|
| `EncryptReader` | `(r io.Reader, w io.Writer, opts StreamEncryptOptions) error` |
| `DecryptReader` | `(r io.Reader, w io.Writer, opts StreamDecryptOptions) error` |
| `EncryptStreamBytes` | `(data []byte, opts StreamEncryptOptions) ([]byte, error)` |
| `DecryptStreamBytes` | `(data []byte, opts StreamDecryptOptions) ([]byte, error)` |

### File Helpers

| Function | Signature |
|----------|-----------|
| `EncryptFileStream` | `(srcPath, dstPath string, opts StreamEncryptOptions) error` |
| `DecryptFile` | `(srcPath, dstPath string, opts DecryptOptions) error` |

### Detection

| Function | Signature |
|----------|-----------|
| `DetectEncryptionType` | `(data []byte, profile Profile) EncryptionType` |
| `IsStreamingEncryption` | `(t EncryptionType) bool` |
| `IsEncryptedData` | `(data []byte, profile Profile) bool` |

### Keyfile

| Function | Signature |
|----------|-----------|
| `GenerateKeyData` | `() (string, error)` |
| `GenerateKeyDataWithOptions` | `(opts KeyFileOptions) (string, error)` |
| `GenerateKeyFile` | `() (KeyFile, error)` |
| `GenerateKeyFileWithOptions` | `(opts KeyFileOptions) (KeyFile, error)` |
| `ParseKeyFile` | `(content []byte, profile Profile) (KeyFile, error)` |
| `ComputeKeyFileHash` | `(keyData string) (string, error)` |

### Profile

| Function | Signature |
|----------|-----------|
| `BrowserCompatProfile` | `() Profile` |

Use zero-value `Profile{}` for browser-compatible defaults (equivalent to `BrowserCompatProfile()`).

### Error Handling

| Function | Signature |
|----------|-----------|
| `IsCryptoErrorCode` | `(err error, code ErrorCode) bool` |

---

## Error Codes

| Constant | Code | Description |
|----------|------|-------------|
| `ErrInvalidInput` | `INVALID_INPUT` | Invalid input parameter |
| `ErrPasswordRequired` | `PASSWORD_REQUIRED` | Password required but not provided |
| `ErrKeyfileRequired` | `KEYFILE_REQUIRED` | Keyfile required but not provided |
| `ErrInvalidPassword` | `INVALID_PASSWORD` | Incorrect password |
| `ErrInvalidKeyfile` | `INVALID_KEYFILE` | Incorrect keyfile |
| `ErrInvalidEncryptedData` | `INVALID_ENCRYPTED_DATA` | Data corrupted or not encrypted |
| `ErrEncryptionFailed` | `ENCRYPTION_FAILED` | Encryption operation failed |
| `ErrDecryptionFailed` | `DECRYPTION_FAILED` | Decryption operation failed |
| `ErrUnsupportedFormat` | `UNSUPPORTED_FORMAT` | Unrecognized format |
