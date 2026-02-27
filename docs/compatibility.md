# Browser Compatibility Spec (v1)

`go-file-crypto` intentionally matches the `@time-file/browser-file-crypto` wire format byte-for-byte. Files encrypted in the browser can be decrypted in Go, and vice versa.

## Cryptographic Defaults

| Parameter | Value |
|-----------|-------|
| Algorithm | AES-256-GCM |
| Password KDF | PBKDF2-SHA256 |
| PBKDF2 Iterations | 100,000 |
| Salt Length | 16 bytes |
| IV Length | 12 bytes |
| Auth Tag Length | 16 bytes |
| Key Length | 32 bytes (256 bits) |
| Stream Format Version | `0x01` |
| Default Chunk Size | 65,536 bytes (64KB) |

## Marker Bytes

| Marker | Hex | Description |
|--------|-----|-------------|
| Password | `0x01` | Standard password-based encryption |
| Keyfile | `0x02` | Standard keyfile-based encryption |
| Password Stream | `0x11` | Streaming password-based encryption |
| Keyfile Stream | `0x12` | Streaming keyfile-based encryption |

---

## Non-Streaming Wire Format

### Password (Marker `0x01`)

```
┌─────────────┬──────────────┬─────────────┬─────────────────────────┐
│ 0x01  (1B)  │ Salt  (16B)  │ IV   (12B)  │ Ciphertext + Tag (16B)  │
└─────────────┴──────────────┴─────────────┴─────────────────────────┘
 Offset: 0      1              17             29
```

| Field | Offset | Size | Description |
|-------|--------|------|-------------|
| Marker | 0 | 1 | `0x01` |
| Salt | 1 | 16 | Random salt for PBKDF2 |
| IV | 17 | 12 | Random initialization vector |
| Ciphertext + Tag | 29 | Variable | AES-GCM encrypted data with appended auth tag |

**Minimum total size**: 45 bytes (1 + 16 + 12 + 16)

### Keyfile (Marker `0x02`)

```
┌─────────────┬─────────────┬─────────────────────────┐
│ 0x02  (1B)  │ IV   (12B)  │ Ciphertext + Tag (16B)  │
└─────────────┴─────────────┴─────────────────────────┘
 Offset: 0      1              13
```

| Field | Offset | Size | Description |
|-------|--------|------|-------------|
| Marker | 0 | 1 | `0x02` |
| IV | 1 | 12 | Random initialization vector |
| Ciphertext + Tag | 13 | Variable | AES-GCM encrypted data with appended auth tag |

**Minimum total size**: 29 bytes (1 + 12 + 16)

---

## Streaming Wire Format

### Password Header (Marker `0x11`) - 34 bytes

```
┌─────────┬─────────┬──────────────┬──────────┬──────────────┬─────────┐
│0x11 (1B)│Ver (1B) │ChunkSize (4B)│Salt (16B)│ BaseIV (12B) │ Chunks  │
└─────────┴─────────┴──────────────┴──────────┴──────────────┴─────────┘
 Offset: 0  1         2              6          22             34
```

| Field | Offset | Size | Endian | Description |
|-------|--------|------|--------|-------------|
| Marker | 0 | 1 | - | `0x11` |
| Version | 1 | 1 | - | `0x01` |
| ChunkSize | 2 | 4 | LE | Plaintext chunk size |
| Salt | 6 | 16 | - | Random salt for PBKDF2 |
| BaseIV | 22 | 12 | - | Base initialization vector |

### Keyfile Header (Marker `0x12`) - 18 bytes

```
┌─────────┬─────────┬──────────────┬──────────────┬─────────┐
│0x12 (1B)│Ver (1B) │ChunkSize (4B)│ BaseIV (12B) │ Chunks  │
└─────────┴─────────┴──────────────┴──────────────┴─────────┘
 Offset: 0  1         2              6              18
```

| Field | Offset | Size | Endian | Description |
|-------|--------|------|--------|-------------|
| Marker | 0 | 1 | - | `0x12` |
| Version | 1 | 1 | - | `0x01` |
| ChunkSize | 2 | 4 | LE | Plaintext chunk size |
| BaseIV | 6 | 12 | - | Base initialization vector |

### Chunk Framing

```
┌───────────────────────┬──────────────────────────────────────┐
│ EncChunkLength (4B LE)│ EncryptedChunkData + AuthTag (16B)   │
└───────────────────────┴──────────────────────────────────────┘
```

| Field | Size | Endian | Description |
|-------|------|--------|-------------|
| EncChunkLength | 4 | LE | Total size of encrypted chunk (ciphertext + tag) |
| Encrypted Data | Variable | - | AES-GCM encrypted chunk |
| Auth Tag | 16 | - | Per-chunk GCM authentication tag (included in data) |

---

## Chunk IV Derivation

For chunk index `i` (0-based):

1. Copy `baseIV` (12 bytes)
2. Interpret last 4 bytes as little-endian `uint32`
3. XOR that value with `i`
4. Write back as little-endian `uint32`

```go
// Go implementation
func deriveChunkIV(baseIV []byte, chunkIndex int) []byte {
	iv := make([]byte, len(baseIV))
	copy(iv, baseIV)
	offset := len(iv) - 4
	val := binary.LittleEndian.Uint32(iv[offset:])
	val ^= uint32(chunkIndex)
	binary.LittleEndian.PutUint32(iv[offset:], val)
	return iv
}
```

```javascript
// Equivalent browser implementation
function deriveChunkIV(baseIV, chunkIndex) {
	const iv = new Uint8Array(baseIV);
	const view = new DataView(iv.buffer);
	const offset = iv.length - 4;
	view.setUint32(offset, view.getUint32(offset, true) ^ chunkIndex, true);
	return iv;
}
```

---

## Keyfile JSON Structure

```json
{
  "version": 1,
  "algorithm": "AES-256-GCM",
  "key": "<base64-encoded-32-byte-raw-key>",
  "createdAt": "2026-01-01T00:00:00.000Z"
}
```

### `computeKeyFileHash` Behavior

1. Base64-decode `key` to raw bytes (32 bytes)
2. SHA-256 hash the raw bytes
3. Return lowercase hex string

---

## Compatibility Checklist

The following must match exactly between Go and browser implementations:

| Aspect | Status |
|--------|--------|
| Marker bytes | `0x01`, `0x02`, `0x11`, `0x12` |
| PBKDF2 iterations | 100,000 |
| Salt/IV/Tag sizes | 16/12/16 bytes |
| GCM tag appending | Tag appended to ciphertext |
| Chunk size encoding | Little-endian uint32 |
| Chunk length encoding | Little-endian uint32 |
| IV derivation | XOR last 4 bytes (LE) with index |
| Keyfile JSON fields | version, algorithm, key, createdAt |
| Key hash | SHA-256 of raw key bytes, hex output |

All of these are verified by the [browser interoperability vector tests](./testing.md).
