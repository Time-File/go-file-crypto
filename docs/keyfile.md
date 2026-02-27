# Keyfile Management

Keyfile-based encryption provides an alternative to passwords. A keyfile contains a 256-bit random key that can be used directly for encryption without key derivation.

## `GenerateKeyFile()`

Generates a new keyfile with a cryptographically secure random key.

### Returns

```go
type KeyFile struct {
	Version   int    `json:"version"`   // Always 1
	Algorithm string `json:"algorithm"` // "AES-256-GCM"
	Key       string `json:"key"`       // Base64-encoded 32-byte key
	CreatedAt string `json:"createdAt"` // RFC3339Nano timestamp
}
```

### Example

```go
import filecrypto "github.com/Time-File/go-file-crypto"

kf, err := filecrypto.GenerateKeyFile()
if err != nil {
	panic(err)
}

fmt.Println(kf.Version)   // 1
fmt.Println(kf.Algorithm) // "AES-256-GCM"
fmt.Println(kf.Key)       // "base64-encoded-32-bytes..."
fmt.Println(kf.CreatedAt) // "2026-02-27T12:34:56.789Z"
```

---

## `GenerateKeyData()` / `GenerateKeyDataWithOptions(opts)`

Generates a base64-encoded key string without the full keyfile structure.

```go
keyData, err := filecrypto.GenerateKeyData()
// keyData = "AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="

// With custom options
keyData, err := filecrypto.GenerateKeyDataWithOptions(filecrypto.KeyFileOptions{
	Rand: customReader,
})
```

---

## `ParseKeyFile(content, profile)`

Parses a keyfile JSON and validates its structure.

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `content` | `[]byte` | JSON bytes of the keyfile |
| `profile` | `Profile` | Crypto profile (zero-value = browser defaults) |

### Returns

`(KeyFile, error)` - Parsed keyfile, or error if invalid.

### Validation Rules

- `version` must be `1`
- `algorithm` must be `"AES-256-GCM"`
- `key` must base64-decode to exactly 32 bytes

### Example

```go
content, _ := os.ReadFile("mykey.tfkey")

kf, err := filecrypto.ParseKeyFile(content, filecrypto.Profile{})
if err != nil {
	if filecrypto.IsCryptoErrorCode(err, filecrypto.ErrInvalidKeyfile) {
		fmt.Println("Invalid keyfile format")
	}
	return
}

// Use for decryption
plain, err := filecrypto.Decrypt(encrypted, filecrypto.DecryptOptions{
	KeyData: kf.Key,
})
```

---

## `ComputeKeyFileHash(keyData)`

Computes a SHA-256 hash of the key for verification purposes. Useful for server-side key verification without exposing the actual key.

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `keyData` | `string` | Base64-encoded key |

### Returns

`(string, error)` - Lowercase hex-encoded SHA-256 hash.

### Process

1. Base64-decode `keyData` to raw bytes
2. Compute SHA-256 hash of raw bytes
3. Return lowercase hex string

### Example

```go
kf, _ := filecrypto.GenerateKeyFile()
hash, err := filecrypto.ComputeKeyFileHash(kf.Key)
if err != nil {
	panic(err)
}

fmt.Println(hash) // "a1b2c3d4e5f6..."

// Store hash on server for later verification
// When user provides keyfile, compute hash and compare
uploadedHash, _ := filecrypto.ComputeKeyFileHash(uploadedKey)
if uploadedHash == storedHash {
	fmt.Println("Keyfile verified")
}
```

---

## Keyfile JSON Format

```json
{
  "version": 1,
  "algorithm": "AES-256-GCM",
  "key": "<base64-encoded-32-bytes>",
  "createdAt": "2026-01-01T00:00:00.000Z"
}
```

| Field | Type | Description |
|-------|------|-------------|
| `version` | `int` | Format version (always `1`) |
| `algorithm` | `string` | Algorithm identifier (`"AES-256-GCM"`) |
| `key` | `string` | Base64-encoded 256-bit key |
| `createdAt` | `string` | ISO 8601 / RFC3339 timestamp |

---

## Keyfile vs Password

| Aspect | Password | Keyfile |
|--------|----------|---------|
| Key Derivation | PBKDF2 (100,000 iterations) | None (direct use) |
| Security | Depends on password strength | Always 256-bit entropy |
| Speed | Slower (key derivation) | Faster |
| Storage | Human memory | File storage |
| Sharing | Easy to communicate | Need secure transfer |
| Marker | `0x01` (standard) / `0x11` (stream) | `0x02` (standard) / `0x12` (stream) |

### When to Use Keyfiles

- Automated systems (no human input)
- Maximum security (256-bit entropy guaranteed)
- Performance-critical applications (no PBKDF2 overhead)
- Server-to-server encryption

### When to Use Passwords

- User-facing applications
- When users need to access from multiple devices
- When file storage is inconvenient

---

## Security Considerations

1. **Keyfile Storage** - Store keyfiles securely, separate from encrypted data
2. **Backup** - Keep backup copies of keyfiles; losing the keyfile means losing the data
3. **Sharing** - Use secure channels (encrypted messaging, in-person) to share keyfiles
4. **Hash Verification** - Use `ComputeKeyFileHash` to verify keyfiles without exposing the key
5. **File Permissions** - Set restrictive file permissions on keyfile storage (`0600`)
