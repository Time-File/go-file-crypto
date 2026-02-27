package gofilecrypto

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

type browserVectors struct {
	Version      int    `json:"version"`
	Password     string `json:"password"`
	KeyData      string `json:"keyData"`
	PlaintextHex string `json:"plaintextHex"`
	Fixed        struct {
		SaltHex           string `json:"saltHex"`
		IVPasswordHex     string `json:"ivPasswordHex"`
		IVKeyfileHex      string `json:"ivKeyfileHex"`
		BaseIVPasswordHex string `json:"baseIVPasswordHex"`
		BaseIVKeyfileHex  string `json:"baseIVKeyfileHex"`
		ChunkSize         int    `json:"chunkSize"`
	} `json:"fixed"`
	Standard struct {
		PasswordHex string `json:"passwordHex"`
		KeyfileHex  string `json:"keyfileHex"`
	} `json:"standard"`
	Stream struct {
		PasswordHex string `json:"passwordHex"`
		KeyfileHex  string `json:"keyfileHex"`
	} `json:"stream"`
}

func loadBrowserVectors(t *testing.T) browserVectors {
	t.Helper()

	path := filepath.Join("testdata", "browser_vectors.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read vectors failed: %v", err)
	}

	var v browserVectors
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("parse vectors failed: %v", err)
	}
	return v
}

func TestDecryptBrowserVectors(t *testing.T) {
	v := loadBrowserVectors(t)
	plaintext := mustHex(t, v.PlaintextHex)

	stdPwd := mustHex(t, v.Standard.PasswordHex)
	got, err := Decrypt(stdPwd, DecryptOptions{Password: v.Password})
	if err != nil {
		t.Fatalf("decrypt standard password vector failed: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("standard password plaintext mismatch")
	}

	stdKey := mustHex(t, v.Standard.KeyfileHex)
	got, err = Decrypt(stdKey, DecryptOptions{KeyData: v.KeyData})
	if err != nil {
		t.Fatalf("decrypt standard keyfile vector failed: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("standard keyfile plaintext mismatch")
	}

	streamPwd := mustHex(t, v.Stream.PasswordHex)
	got, err = Decrypt(streamPwd, DecryptOptions{Password: v.Password})
	if err != nil {
		t.Fatalf("decrypt stream password vector failed: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("stream password plaintext mismatch")
	}

	streamKey := mustHex(t, v.Stream.KeyfileHex)
	got, err = Decrypt(streamKey, DecryptOptions{KeyData: v.KeyData})
	if err != nil {
		t.Fatalf("decrypt stream keyfile vector failed: %v", err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatalf("stream keyfile plaintext mismatch")
	}
}

func TestEncryptMatchesBrowserVectors(t *testing.T) {
	v := loadBrowserVectors(t)
	plaintext := mustHex(t, v.PlaintextHex)

	stdPwdExpected := mustHex(t, v.Standard.PasswordHex)
	stdPwdOut, err := Encrypt(plaintext, EncryptOptions{
		Password: v.Password,
		Rand:     newStaticReader(v.Fixed.SaltHex, v.Fixed.IVPasswordHex),
	})
	if err != nil {
		t.Fatalf("encrypt standard password failed: %v", err)
	}
	if !bytes.Equal(stdPwdOut, stdPwdExpected) {
		t.Fatalf("standard password vector mismatch\nwant=%s\ngot =%s", hex.EncodeToString(stdPwdExpected), hex.EncodeToString(stdPwdOut))
	}

	stdKeyExpected := mustHex(t, v.Standard.KeyfileHex)
	stdKeyOut, err := Encrypt(plaintext, EncryptOptions{
		KeyData: v.KeyData,
		Rand:    newStaticReader(v.Fixed.IVKeyfileHex),
	})
	if err != nil {
		t.Fatalf("encrypt standard keyfile failed: %v", err)
	}
	if !bytes.Equal(stdKeyOut, stdKeyExpected) {
		t.Fatalf("standard keyfile vector mismatch")
	}

	streamPwdExpected := mustHex(t, v.Stream.PasswordHex)
	streamPwdOut, err := EncryptStreamBytes(plaintext, StreamEncryptOptions{
		Password:  v.Password,
		ChunkSize: v.Fixed.ChunkSize,
		Rand:      newStaticReader(v.Fixed.SaltHex, v.Fixed.BaseIVPasswordHex),
	})
	if err != nil {
		t.Fatalf("encrypt stream password failed: %v", err)
	}
	if !bytes.Equal(streamPwdOut, streamPwdExpected) {
		t.Fatalf("stream password vector mismatch")
	}

	streamKeyExpected := mustHex(t, v.Stream.KeyfileHex)
	streamKeyOut, err := EncryptStreamBytes(plaintext, StreamEncryptOptions{
		KeyData:   v.KeyData,
		ChunkSize: v.Fixed.ChunkSize,
		Rand:      newStaticReader(v.Fixed.BaseIVKeyfileHex),
	})
	if err != nil {
		t.Fatalf("encrypt stream keyfile failed: %v", err)
	}
	if !bytes.Equal(streamKeyOut, streamKeyExpected) {
		t.Fatalf("stream keyfile vector mismatch")
	}
}
