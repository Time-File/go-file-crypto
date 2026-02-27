# Streaming Encryption

Memory-efficient encryption and decryption for large files using Go's `io.Reader`/`io.Writer` interfaces.

## Overview

The streaming API allows you to encrypt/decrypt files that are too large to fit in memory. Instead of loading the entire file at once, data is processed in configurable chunks (default: 64KB).

### Key Features

- **Memory Efficient** - Only loads one chunk at a time (O(chunk size) vs O(file size))
- **Chunk-based Authentication** - Each chunk has its own GCM authentication tag
- **Configurable Chunk Size** - Adjust based on your memory constraints
- **Progress Tracking** - Real-time progress updates with bytes processed
- **io.Reader/io.Writer** - Idiomatic Go streaming interface

---

## Reader/Writer API

### `EncryptReader(r, w, opts)`

Encrypts data from an `io.Reader` and writes encrypted output to an `io.Writer`.

```go
import filecrypto "github.com/Time-File/go-file-crypto"

src, _ := os.Open("largefile.bin")
defer src.Close()

dst, _ := os.Create("largefile.enc")
defer dst.Close()

err := filecrypto.EncryptReader(src, dst, filecrypto.StreamEncryptOptions{
	Password:  "secret",
	ChunkSize: 1024 * 1024, // 1MB chunks
	OnProgress: func(p filecrypto.Progress) {
		fmt.Printf("%s: %d%%\n", p.Phase, p.Progress)
	},
})
```

#### StreamEncryptOptions

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `Password` | `string` | - | Password for encryption |
| `KeyData` | `string` | - | Base64-encoded key |
| `ChunkSize` | `int` | `65536` (64KB) | Size of each chunk in bytes |
| `TotalBytes` | `int64` | `0` | Total size for progress calculation |
| `Profile` | `Profile` | - | Custom crypto profile |
| `Rand` | `io.Reader` | - | Custom random source |
| `OnProgress` | `func(Progress)` | - | Progress callback |

---

### `DecryptReader(r, w, opts)`

Decrypts streaming-encrypted data from an `io.Reader` and writes plaintext to an `io.Writer`.

```go
srcEnc, _ := os.Open("largefile.enc")
defer srcEnc.Close()

dstPlain, _ := os.Create("largefile.dec")
defer dstPlain.Close()

err := filecrypto.DecryptReader(srcEnc, dstPlain, filecrypto.StreamDecryptOptions{
	Password: "secret",
	OnProgress: func(p filecrypto.Progress) {
		fmt.Printf("Decrypted %d bytes\n", p.ProcessedBytes)
	},
})
```

#### StreamDecryptOptions

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `Password` | `string` | - | Password for decryption |
| `KeyData` | `string` | - | Base64-encoded key |
| `TotalBytes` | `int64` | `0` | Total size for progress calculation |
| `Profile` | `Profile` | - | Custom crypto profile |
| `OnProgress` | `func(Progress)` | - | Progress callback |

---

## Byte Slice API

For in-memory streaming (when you have the full data but want chunk-based format):

### `EncryptStreamBytes(data, opts)`

```go
encrypted, err := filecrypto.EncryptStreamBytes(data, filecrypto.StreamEncryptOptions{
	Password:  "secret",
	ChunkSize: 64 * 1024,
})
```

### `DecryptStreamBytes(data, opts)`

```go
plain, err := filecrypto.DecryptStreamBytes(encrypted, filecrypto.StreamDecryptOptions{
	Password: "secret",
})
```

---

## File Helpers

### `EncryptFileStream(srcPath, dstPath, opts)`

Encrypts a file directly. Always writes streaming format (`0x11` or `0x12`).

```go
err := filecrypto.EncryptFileStream("secret.pdf", "secret.pdf.enc", filecrypto.StreamEncryptOptions{
	Password:  "secret",
	ChunkSize: 1024 * 1024, // 1MB chunks
})
```

### `DecryptFile(srcPath, dstPath, opts)`

Decrypts a file. Auto-detects both standard and streaming formats.

```go
err := filecrypto.DecryptFile("secret.pdf.enc", "secret.pdf", filecrypto.DecryptOptions{
	Password: "secret",
})
```

---

## Streaming File Format

Streaming encrypted files have a different format from standard encrypted files:

```
Password-based Streaming (marker 0x11):
┌─────────────┬────────────┬──────────────┬──────────────┬──────────────┬─────────┐
│ Marker (1B) │ Version(1B)│ ChunkSize(4B)│ Salt (16B)   │ BaseIV (12B) │ Chunks  │
└─────────────┴────────────┴──────────────┴──────────────┴──────────────┴─────────┘

Keyfile-based Streaming (marker 0x12):
┌─────────────┬────────────┬──────────────┬──────────────┬─────────┐
│ Marker (1B) │ Version(1B)│ ChunkSize(4B)│ BaseIV (12B) │ Chunks  │
└─────────────┴────────────┴──────────────┴──────────────┴─────────┘

Each Chunk:
┌───────────────────┬─────────────────────────────────┐
│ ChunkLength (4B)  │ EncryptedData + AuthTag (16B)   │
└───────────────────┴─────────────────────────────────┘
```

- All multi-byte integers are little-endian.
- ChunkSize is the plaintext chunk size (actual encrypted chunks are slightly larger due to GCM tag).

### IV Derivation

Each chunk uses a unique IV derived from the base IV:

1. Copy `baseIV` (12 bytes)
2. Interpret the last 4 bytes as little-endian `uint32`
3. XOR with chunk index (0-based)
4. Write back as little-endian

This ensures no IV reuse while maintaining compatibility with the browser implementation.

---

## Best Practices

1. **Choose Appropriate Chunk Size**
   - Smaller chunks = less memory, more overhead
   - Larger chunks = more memory, less overhead
   - Default 64KB works well for most cases
   - Use 1MB+ for very large files on systems with sufficient memory

2. **Set TotalBytes for Progress**
   - Progress percentage requires knowing total size
   - For files: use `os.Stat()` to get size before encryption

3. **Handle Errors per Chunk**
   - Each chunk is independently authenticated
   - Corrupted chunks will cause an immediate error

4. **Use File Helpers for Simple Cases**
   - `EncryptFileStream` / `DecryptFile` handle file I/O automatically
   - Use Reader/Writer API when you need custom I/O pipelines
