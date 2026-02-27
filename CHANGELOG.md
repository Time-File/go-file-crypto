# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-02-27

### Added

- **`Encrypt`** / **`Decrypt`** - Standard AES-256-GCM encryption and decryption
  - Password-based encryption with PBKDF2-SHA256 key derivation (100,000 iterations)
  - Keyfile-based encryption with direct 256-bit key usage
  - Auto-detection of encryption type from marker byte during decryption
- **`EncryptAuto`** - Hybrid encryption that automatically switches to streaming for large data
  - Configurable size threshold (default: 100MB)
  - Transparent format selection
- **Streaming Encryption/Decryption** for memory-efficient large file handling
  - `EncryptReader` / `DecryptReader` - Stream-based `io.Reader`/`io.Writer` API
  - `EncryptStreamBytes` / `DecryptStreamBytes` - In-memory streaming for `[]byte`
  - `EncryptFileStream` / `DecryptFile` - File-level helpers with auto-detection
  - Chunk-based processing with configurable chunk size (default: 64KB)
  - Independent authentication per chunk
- **Keyfile Management**
  - `GenerateKeyFile` / `GenerateKeyData` - Cryptographic key generation
  - `ParseKeyFile` - JSON keyfile parsing with validation
  - `ComputeKeyFileHash` - SHA-256 hash for server-side verification
- **Detection Utilities**
  - `DetectEncryptionType` - Identify encryption method from marker byte
  - `IsEncryptedData` - Quick check if data is encrypted
  - `IsStreamingEncryption` - Check if type is streaming format
- **Progress Callbacks** - Track `deriving_key`, `encrypting`, `decrypting`, `complete` phases
- **Custom Profile** - Configurable salt, IV, tag lengths, markers, chunk sizes
- **Error Handling** - Typed `CryptoError` with 9 error codes and `IsCryptoErrorCode` helper
- Full browser compatibility with `@time-file/browser-file-crypto` wire format
- Browser interoperability vector tests against WebCrypto output
- Zero external dependencies (Go 1.24+ standard library only)
