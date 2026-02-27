# API Reference

Package name:

`github.com/Time-File/go-file-crypto`

## Core Types

### `EncryptOptions`

- `Password string`
- `KeyData string`
- `Profile Profile`
- `Rand io.Reader`
- `OnProgress func(Progress)`

### `DecryptOptions`

- `Password string`
- `KeyData string`
- `Profile Profile`
- `OnProgress func(Progress)`

### `StreamEncryptOptions`

- `Password string`
- `KeyData string`
- `ChunkSize int`
- `TotalBytes int64`
- `Profile Profile`
- `Rand io.Reader`
- `OnProgress func(Progress)`

### `StreamDecryptOptions`

- `Password string`
- `KeyData string`
- `TotalBytes int64`
- `Profile Profile`
- `OnProgress func(Progress)`

### `AutoEncryptOptions`

- `Password string`
- `KeyData string`
- `AutoStreaming bool`
- `StreamingThreshold int`
- `ChunkSize int`
- `Profile Profile`
- `Rand io.Reader`
- `OnProgress func(Progress)`

### `Progress`

- `Phase ProgressPhase` (`deriving_key`, `encrypting`, `decrypting`, `complete`)
- `Progress int`
- `ProcessedBytes int64`
- `TotalBytes int64`
- `ProcessedChunk int`

## Functions

### Standard

- `Encrypt(data []byte, opts EncryptOptions) ([]byte, error)`
- `Decrypt(encrypted []byte, opts DecryptOptions) ([]byte, error)`
- `EncryptAuto(data []byte, opts AutoEncryptOptions) ([]byte, error)`

### Streaming

- `EncryptReader(r io.Reader, w io.Writer, opts StreamEncryptOptions) error`
- `DecryptReader(r io.Reader, w io.Writer, opts StreamDecryptOptions) error`
- `EncryptStreamBytes(data []byte, opts StreamEncryptOptions) ([]byte, error)`
- `DecryptStreamBytes(data []byte, opts StreamDecryptOptions) ([]byte, error)`

### File Helpers

- `EncryptFileStream(srcPath, dstPath string, opts StreamEncryptOptions) error`
- `DecryptFile(srcPath, dstPath string, opts DecryptOptions) error`

### Detection

- `DetectEncryptionType(data []byte, profile Profile) EncryptionType`
- `IsStreamingEncryption(t EncryptionType) bool`
- `IsEncryptedData(data []byte, profile Profile) bool`

### Keyfile

- `GenerateKeyData() (string, error)`
- `GenerateKeyDataWithOptions(opts KeyFileOptions) (string, error)`
- `GenerateKeyFile() (KeyFile, error)`
- `GenerateKeyFileWithOptions(opts KeyFileOptions) (KeyFile, error)`
- `ParseKeyFile(content []byte, profile Profile) (KeyFile, error)`
- `ComputeKeyFileHash(keyData string) (string, error)`

### Profile

- `BrowserCompatProfile() Profile`

Use zero-value `Profile{}` if you want browser-compatible defaults.

## Error Codes

- `ErrInvalidInput`
- `ErrPasswordRequired`
- `ErrKeyfileRequired`
- `ErrInvalidPassword`
- `ErrInvalidKeyfile`
- `ErrInvalidEncryptedData`
- `ErrEncryptionFailed`
- `ErrDecryptionFailed`
- `ErrUnsupportedFormat`

Use helper:

`IsCryptoErrorCode(err, code)`
