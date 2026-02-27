package gofilecrypto

import "io"

type EncryptionType string

const (
	EncryptionTypePassword       EncryptionType = "password"
	EncryptionTypeKeyfile        EncryptionType = "keyfile"
	EncryptionTypePasswordStream EncryptionType = "password-stream"
	EncryptionTypeKeyfileStream  EncryptionType = "keyfile-stream"
	EncryptionTypeUnknown        EncryptionType = "unknown"
)

type ProgressPhase string

const (
	ProgressPhaseDerivingKey ProgressPhase = "deriving_key"
	ProgressPhaseEncrypting  ProgressPhase = "encrypting"
	ProgressPhaseDecrypting  ProgressPhase = "decrypting"
	ProgressPhaseComplete    ProgressPhase = "complete"
)

type Progress struct {
	Phase          ProgressPhase
	Progress       int
	ProcessedBytes int64
	TotalBytes     int64
	ProcessedChunk int
}

type EncryptOptions struct {
	Password   string
	KeyData    string
	Profile    Profile
	Rand       io.Reader
	OnProgress func(Progress)
}

type DecryptOptions struct {
	Password   string
	KeyData    string
	Profile    Profile
	OnProgress func(Progress)
}

type StreamEncryptOptions struct {
	Password   string
	KeyData    string
	ChunkSize  int
	TotalBytes int64
	Profile    Profile
	Rand       io.Reader
	OnProgress func(Progress)
}

type StreamDecryptOptions struct {
	Password   string
	KeyData    string
	TotalBytes int64
	Profile    Profile
	OnProgress func(Progress)
}

type AutoEncryptOptions struct {
	Password           string
	KeyData            string
	AutoStreaming      bool
	StreamingThreshold int
	ChunkSize          int
	Profile            Profile
	Rand               io.Reader
	OnProgress         func(Progress)
}

type KeyFile struct {
	Version   int    `json:"version"`
	Algorithm string `json:"algorithm"`
	Key       string `json:"key"`
	CreatedAt string `json:"createdAt"`
}
