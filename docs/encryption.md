# Encryption & Decryption

Core encryption and decryption functions for file handling.

## `Encrypt(data, opts)`

Encrypts data using AES-256-GCM.

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `data` | `[]byte` | The plaintext data to encrypt |
| `opts` | `EncryptOptions` | Encryption options |

### EncryptOptions

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `Password` | `string` | One of Password/KeyData | Password for encryption |
| `KeyData` | `string` | One of Password/KeyData | Base64-encoded 32-byte key |
| `Profile` | `Profile` | No | Custom crypto profile (zero-value = browser defaults) |
| `Rand` | `io.Reader` | No | Custom random source (default: `crypto/rand`) |
| `OnProgress` | `func(Progress)` | No | Progress callback |

### Returns

`([]byte, error)` - Encrypted bytes with marker, salt/IV, ciphertext, and auth tag.

### Example

```go
import filecrypto "github.com/Time-File/go-file-crypto"

// Password-based encryption
encrypted, err := filecrypto.Encrypt(data, filecrypto.EncryptOptions{
	Password: "my-secret-password",
	OnProgress: func(p filecrypto.Progress) {
		fmt.Printf("%s: %d%%\n", p.Phase, p.Progress)
	},
})

// Keyfile-based encryption
encrypted, err := filecrypto.Encrypt(data, filecrypto.EncryptOptions{
	KeyData: keyFile.Key,
})
```

### Errors

| Error Code | Description |
|------------|-------------|
| `ErrPasswordRequired` | Neither Password nor KeyData provided |
| `ErrInvalidInput` | Invalid input data |
| `ErrEncryptionFailed` | Encryption operation failed |

---

## `Decrypt(encrypted, opts)`

Decrypts data that was encrypted with `Encrypt`. Automatically detects password vs keyfile mode from the marker byte.

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `encrypted` | `[]byte` | The encrypted data |
| `opts` | `DecryptOptions` | Decryption options |

### DecryptOptions

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `Password` | `string` | For password-encrypted data | Password for decryption |
| `KeyData` | `string` | For keyfile-encrypted data | Base64-encoded key |
| `Profile` | `Profile` | No | Custom crypto profile |
| `OnProgress` | `func(Progress)` | No | Progress callback |

### Returns

`([]byte, error)` - Decrypted plaintext bytes.

### Example

```go
plain, err := filecrypto.Decrypt(encrypted, filecrypto.DecryptOptions{
	Password: "my-secret-password",
	OnProgress: func(p filecrypto.Progress) {
		fmt.Printf("%s: %d%%\n", p.Phase, p.Progress)
	},
})
if err != nil {
	if filecrypto.IsCryptoErrorCode(err, filecrypto.ErrInvalidPassword) {
		fmt.Println("Wrong password")
	}
}
```

### Errors

| Error Code | Description |
|------------|-------------|
| `ErrPasswordRequired` | Password-encrypted data but no password provided |
| `ErrKeyfileRequired` | Keyfile-encrypted data but no KeyData provided |
| `ErrInvalidPassword` | Incorrect password |
| `ErrInvalidKeyfile` | Incorrect keyfile |
| `ErrInvalidEncryptedData` | Data is corrupted or not encrypted |
| `ErrUnsupportedFormat` | Unrecognized encryption format |

---

## `EncryptAuto(data, opts)`

Automatically switches between standard and streaming encryption based on data size.

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `data` | `[]byte` | The plaintext data to encrypt |
| `opts` | `AutoEncryptOptions` | Auto encryption options |

### AutoEncryptOptions

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `Password` | `string` | - | Password for encryption |
| `KeyData` | `string` | - | Base64-encoded key |
| `AutoStreaming` | `bool` | `false` | Enable auto-switching |
| `StreamingThreshold` | `int` | `104857600` (100MB) | Size threshold for streaming |
| `ChunkSize` | `int` | `65536` (64KB) | Chunk size when streaming |
| `Profile` | `Profile` | - | Custom crypto profile |
| `Rand` | `io.Reader` | - | Custom random source |
| `OnProgress` | `func(Progress)` | - | Progress callback |

### Example

```go
encrypted, err := filecrypto.EncryptAuto(largeData, filecrypto.AutoEncryptOptions{
	Password:           "secret",
	AutoStreaming:       true,
	StreamingThreshold: 50 * 1024 * 1024, // 50MB
	ChunkSize:          1024 * 1024,       // 1MB chunks
})

// Decrypt handles both formats automatically
plain, err := filecrypto.Decrypt(encrypted, filecrypto.DecryptOptions{
	Password: "secret",
})
```

---

## Progress

Both encryption and decryption support progress callbacks.

```go
type Progress struct {
	Phase          ProgressPhase // Current phase
	Progress       int           // 0-100
	ProcessedBytes int64         // Bytes processed so far
	TotalBytes     int64         // Total bytes (if known)
	ProcessedChunk int           // Chunks processed (streaming only)
}
```

### Phases

| Phase | Description |
|-------|-------------|
| `deriving_key` | PBKDF2 key derivation in progress |
| `encrypting` | AES-GCM encryption in progress |
| `decrypting` | AES-GCM decryption in progress |
| `complete` | Operation finished |
