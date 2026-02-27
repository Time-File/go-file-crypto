package gofilecrypto

const (
	// Browser-compatible cryptographic defaults.
	SaltLength       = 16
	IVLength         = 12
	KeyLengthBytes   = 32
	AuthTagLength    = 16
	PBKDF2Iterations = 100_000

	EncryptionMarkerPassword       byte = 0x01
	EncryptionMarkerKeyfile        byte = 0x02
	EncryptionMarkerPasswordStream byte = 0x11
	EncryptionMarkerKeyfileStream  byte = 0x12

	StreamFormatVersion byte = 0x01
	DefaultChunkSize         = 64 * 1024

	DefaultStreamingThreshold = 100 * 1024 * 1024 // 100MB
)

const (
	minEncryptedSizePassword = 1 + SaltLength + IVLength + AuthTagLength
	minEncryptedSizeKeyfile  = 1 + IVLength + AuthTagLength

	streamHeaderSizePassword = 1 + 1 + 4 + SaltLength + IVLength // 34
	streamHeaderSizeKeyfile  = 1 + 1 + 4 + IVLength              // 18
)
