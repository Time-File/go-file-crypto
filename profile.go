package gofilecrypto

type Profile struct {
	SaltLength       int
	IVLength         int
	KeyLengthBytes   int
	AuthTagLength    int
	PBKDF2Iterations int

	MarkerPassword       byte
	MarkerKeyfile        byte
	MarkerPasswordStream byte
	MarkerKeyfileStream  byte

	StreamVersion    byte
	DefaultChunkSize int
}

func BrowserCompatProfile() Profile {
	return Profile{
		SaltLength:       SaltLength,
		IVLength:         IVLength,
		KeyLengthBytes:   KeyLengthBytes,
		AuthTagLength:    AuthTagLength,
		PBKDF2Iterations: PBKDF2Iterations,

		MarkerPassword:       EncryptionMarkerPassword,
		MarkerKeyfile:        EncryptionMarkerKeyfile,
		MarkerPasswordStream: EncryptionMarkerPasswordStream,
		MarkerKeyfileStream:  EncryptionMarkerKeyfileStream,

		StreamVersion:    StreamFormatVersion,
		DefaultChunkSize: DefaultChunkSize,
	}
}

func normalizeProfile(profile Profile) Profile {
	p := profile
	defaults := BrowserCompatProfile()

	if p.SaltLength <= 0 {
		p.SaltLength = defaults.SaltLength
	}
	if p.IVLength <= 0 {
		p.IVLength = defaults.IVLength
	}
	if p.KeyLengthBytes <= 0 {
		p.KeyLengthBytes = defaults.KeyLengthBytes
	}
	if p.AuthTagLength <= 0 {
		p.AuthTagLength = defaults.AuthTagLength
	}
	if p.PBKDF2Iterations <= 0 {
		p.PBKDF2Iterations = defaults.PBKDF2Iterations
	}
	if p.MarkerPassword == 0 {
		p.MarkerPassword = defaults.MarkerPassword
	}
	if p.MarkerKeyfile == 0 {
		p.MarkerKeyfile = defaults.MarkerKeyfile
	}
	if p.MarkerPasswordStream == 0 {
		p.MarkerPasswordStream = defaults.MarkerPasswordStream
	}
	if p.MarkerKeyfileStream == 0 {
		p.MarkerKeyfileStream = defaults.MarkerKeyfileStream
	}
	if p.StreamVersion == 0 {
		p.StreamVersion = defaults.StreamVersion
	}
	if p.DefaultChunkSize <= 0 {
		p.DefaultChunkSize = defaults.DefaultChunkSize
	}

	return p
}
