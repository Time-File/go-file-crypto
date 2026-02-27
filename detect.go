package gofilecrypto

func DetectEncryptionType(data []byte, profile Profile) EncryptionType {
	p := normalizeProfile(profile)
	if len(data) < 1 {
		return EncryptionTypeUnknown
	}

	switch data[0] {
	case p.MarkerPassword:
		return EncryptionTypePassword
	case p.MarkerKeyfile:
		return EncryptionTypeKeyfile
	case p.MarkerPasswordStream:
		return EncryptionTypePasswordStream
	case p.MarkerKeyfileStream:
		return EncryptionTypeKeyfileStream
	default:
		return EncryptionTypeUnknown
	}
}

func IsStreamingEncryption(t EncryptionType) bool {
	return t == EncryptionTypePasswordStream || t == EncryptionTypeKeyfileStream
}

func IsEncryptedData(data []byte, profile Profile) bool {
	p := normalizeProfile(profile)
	if len(data) < 1 {
		return false
	}

	minPassword := 1 + p.SaltLength + p.IVLength + p.AuthTagLength
	minKeyfile := 1 + p.IVLength + p.AuthTagLength
	minStreamPassword := 1 + 1 + 4 + p.SaltLength + p.IVLength
	minStreamKeyfile := 1 + 1 + 4 + p.IVLength

	switch data[0] {
	case p.MarkerPassword:
		return len(data) >= minPassword
	case p.MarkerKeyfile:
		return len(data) >= minKeyfile
	case p.MarkerPasswordStream:
		return len(data) >= minStreamPassword
	case p.MarkerKeyfileStream:
		return len(data) >= minStreamKeyfile
	default:
		return false
	}
}
