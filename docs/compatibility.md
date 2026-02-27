# Browser Compatibility Spec (v1)

`go-file-crypto` intentionally matches `@time-file/browser-file-crypto` format.

## Crypto Defaults

- Algorithm: `AES-256-GCM`
- Password KDF: `PBKDF2-SHA256`
- PBKDF2 iterations: `100000`
- Salt length: `16` bytes
- IV length: `12` bytes
- Auth tag length: `16` bytes
- Stream format version: `0x01`
- Default stream chunk size: `65536` bytes

## Marker Bytes

- `0x01`: password, non-streaming
- `0x02`: keyfile, non-streaming
- `0x11`: password, streaming
- `0x12`: keyfile, streaming

## Non-Streaming Wire Format

Password:

`[0x01] + [salt:16] + [iv:12] + [ciphertext || gcm_tag:16]`

Keyfile:

`[0x02] + [iv:12] + [ciphertext || gcm_tag:16]`

## Streaming Wire Format

Password header (`34` bytes):

`[0x11] + [version:1] + [chunkSize:4 LE] + [salt:16] + [baseIV:12]`

Keyfile header (`18` bytes):

`[0x12] + [version:1] + [chunkSize:4 LE] + [baseIV:12]`

Chunk framing:

`[encryptedChunkLength:4 LE] + [encryptedChunk:ciphertext||tag]`

## Chunk IV Derivation

For chunk index `i` (`0`-based):

1. Copy `baseIV`.
2. Interpret last 4 bytes as little-endian `uint32`.
3. XOR that value with `i`.
4. Write back as little-endian.

Equivalent to browser implementation (`DataView getUint32/setUint32` with LE).

## Keyfile JSON

Expected structure:

```json
{
  "version": 1,
  "algorithm": "AES-256-GCM",
  "key": "<base64 32-byte raw key>",
  "createdAt": "2026-01-01T00:00:00.000Z"
}
```

`computeKeyFileHash` behavior:

1. Base64-decode `key`.
2. SHA-256 hash raw key bytes.
3. Return lowercase hex string.
