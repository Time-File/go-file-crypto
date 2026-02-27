# Type Detection

Utilities for detecting encryption types and checking if data is encrypted.

## `DetectEncryptionType(data, profile)`

Detects the encryption type of encrypted data by reading the marker byte.

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `data` | `[]byte` | The encrypted data to check |
| `profile` | `Profile` | Crypto profile (zero-value = browser defaults) |

### Returns

`EncryptionType` (string)

```go
type EncryptionType string

const (
	EncryptionTypePassword       EncryptionType = "password"        // Marker 0x01
	EncryptionTypeKeyfile        EncryptionType = "keyfile"         // Marker 0x02
	EncryptionTypePasswordStream EncryptionType = "password-stream" // Marker 0x11
	EncryptionTypeKeyfileStream  EncryptionType = "keyfile-stream"  // Marker 0x12
	EncryptionTypeUnknown        EncryptionType = "unknown"         // Not encrypted
)
```

### Example

```go
import filecrypto "github.com/Time-File/go-file-crypto"

t := filecrypto.DetectEncryptionType(data, filecrypto.Profile{})

switch t {
case filecrypto.EncryptionTypePassword:
	plain, err := filecrypto.Decrypt(data, filecrypto.DecryptOptions{Password: password})
case filecrypto.EncryptionTypeKeyfile:
	plain, err := filecrypto.Decrypt(data, filecrypto.DecryptOptions{KeyData: keyData})
case filecrypto.EncryptionTypePasswordStream:
	plain, err := filecrypto.DecryptStreamBytes(data, filecrypto.StreamDecryptOptions{Password: password})
case filecrypto.EncryptionTypeKeyfileStream:
	plain, err := filecrypto.DecryptStreamBytes(data, filecrypto.StreamDecryptOptions{KeyData: keyData})
case filecrypto.EncryptionTypeUnknown:
	fmt.Println("Not encrypted with this library")
}
```

---

## `IsEncryptedData(data, profile)`

Quick check to determine if data was encrypted with this library.

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `data` | `[]byte` | The data to check |
| `profile` | `Profile` | Crypto profile |

### Returns

`bool` - `true` if the data appears to be encrypted.

### Example

```go
if filecrypto.IsEncryptedData(data, filecrypto.Profile{}) {
	// Show decryption UI
} else {
	// Show encryption UI
}
```

### Note

This is a format check, not a cryptographic verification. It checks:
1. Data is not empty
2. First byte is a valid marker (`0x01`, `0x02`, `0x11`, or `0x12`)

---

## `IsStreamingEncryption(t)`

Helper function to check if an encryption type is a streaming format.

### Parameters

| Parameter | Type | Description |
|-----------|------|-------------|
| `t` | `EncryptionType` | The encryption type to check |

### Returns

`bool` - `true` if the type is `"password-stream"` or `"keyfile-stream"`.

### Example

```go
t := filecrypto.DetectEncryptionType(data, filecrypto.Profile{})

if filecrypto.IsStreamingEncryption(t) {
	err := filecrypto.DecryptReader(reader, writer, filecrypto.StreamDecryptOptions{
		Password: password,
	})
} else if t != filecrypto.EncryptionTypeUnknown {
	plain, err := filecrypto.Decrypt(data, filecrypto.DecryptOptions{
		Password: password,
	})
}
```

---

## Marker Bytes

| Marker | Hex | Type | Description |
|--------|-----|------|-------------|
| Password | `0x01` | Standard | Password-based encryption |
| Keyfile | `0x02` | Standard | Keyfile-based encryption |
| Password Stream | `0x11` | Streaming | Streaming password-based encryption |
| Keyfile Stream | `0x12` | Streaming | Streaming keyfile-based encryption |

### Auto-Detection in Decrypt

Note that `Decrypt()` and `DecryptFile()` already perform auto-detection internally. You only need to use these detection utilities when you want to:

- Display the encryption type to users
- Choose different handling logic based on format
- Validate data before attempting decryption
