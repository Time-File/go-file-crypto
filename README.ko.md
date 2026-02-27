# go-file-crypto

<p align="center">
  <code>@time-file/browser-file-crypto</code>와 완전 호환되는, 의존성 없는 Go 파일 암호화 모듈입니다.
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/Time-File/go-file-crypto"><img src="https://pkg.go.dev/badge/github.com/Time-File/go-file-crypto.svg" alt="Go Reference" /></a>
  <a href="https://goreportcard.com/report/github.com/Time-File/go-file-crypto"><img src="https://goreportcard.com/badge/github.com/Time-File/go-file-crypto" alt="Go Report Card" /></a>
  <a href="https://github.com/Time-File/go-file-crypto/stargazers"><img src="https://img.shields.io/github/stars/Time-File/go-file-crypto?style=flat" alt="stars" /></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="License: MIT" /></a>
</p>

<p align="center">
  <a href="https://github.com/Time-File/go-file-crypto/blob/main/README.md">English</a> | <strong>한국어</strong>
</p>

## 특징

- **Zero-Dependency** - Go 표준 라이브러리만 사용 (Go 1.24+)
- **브라우저 호환** - `@time-file/browser-file-crypto`와 동일한 와이어 포맷
- **AES-256-GCM** - 업계 표준 인증 암호화 방식
- **비밀번호 & 키파일** - 용도에 따라 두 가지 모드 지원
- **스트리밍 지원** - `io.Reader`/`io.Writer` 기반 메모리 효율적 대용량 파일 처리
- **자동 감지** - 암호화 포맷을 자동으로 감지하여 복호화
- **진행률 콜백** - 암호화/복호화 진행 상황 추적
- **커스텀 프로파일** - salt, IV, tag, 청크 크기 및 마커 설정 가능

## 왜 사용해야 하나요?

`time-file` 에코시스템에는 이미 `@time-file/browser-file-crypto`를 통한 브라우저 네이티브 암호화가 있습니다. 이 모듈은 **동일한 데이터 포맷을 Go에서** 제공하여, 암호화된 파일이 런타임 간에 원활하게 이동할 수 있게 합니다:

```
브라우저  ──암호화──►  .enc 파일  ──복호화──►  Go 서버
Go CLI   ──암호화──►  .enc 파일  ──복호화──►  브라우저
```

이 라이브러리 없이는 다음을 직접 처리해야 합니다:

- ❌ 마커 바이트와 헤더 레이아웃 일치
- ❌ 동일한 PBKDF2 파라미터 및 salt 처리
- ❌ 리틀엔디안 청크 크기 인코딩
- ❌ 스트리밍용 청크별 IV 유도
- ❌ GCM 태그 추가 방식 차이

> 이 라이브러리가 모든 것을 처리합니다.

```go
// ✅ go-file-crypto 사용
enc, _ := filecrypto.Encrypt(data, filecrypto.EncryptOptions{Password: "secret"})
dec, _ := filecrypto.Decrypt(enc, filecrypto.DecryptOptions{Password: "secret"})
```

**끝입니다.** 브라우저에서 암호화한 파일을 Go에서 복호화할 수 있고, 그 반대도 가능합니다.

## 비교

| 기능 | `crypto/aes` (직접) | age | go-file-crypto |
|------|---------------------|-----|----------------|
| 브라우저 호환 | ❌ | ❌ | **✅** |
| 의존성 없음 | ✅ | ❌ | **✅** |
| 파일 특화 API | ❌ | ✅ | **✅** |
| 스트리밍 지원 | 수동 | ✅ | **✅** |
| 비밀번호 + 키파일 | 수동 | ❌ | **✅** |
| 포맷 자동 감지 | ❌ | ❌ | **✅** |
| 진행률 콜백 | ❌ | ❌ | **✅** |

## 요구 사항

- Go **1.24+**
  - 표준 라이브러리 `crypto/pbkdf2` 사용 (Go 1.24에서 추가)

## 설치

```bash
go get github.com/Time-File/go-file-crypto
```

## 빠른 시작

```go
package main

import (
	"fmt"

	filecrypto "github.com/Time-File/go-file-crypto"
)

func main() {
	plain := []byte("hello-go-file-crypto")

	// 암호화
	enc, err := filecrypto.Encrypt(plain, filecrypto.EncryptOptions{
		Password: "secret-password",
	})
	if err != nil {
		panic(err)
	}

	// 복호화
	dec, err := filecrypto.Decrypt(enc, filecrypto.DecryptOptions{
		Password: "secret-password",
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(string(dec)) // "hello-go-file-crypto"
}
```

## API

### 표준 암호화 / 복호화

```go
// 비밀번호 기반
encrypted, err := filecrypto.Encrypt(data, filecrypto.EncryptOptions{
	Password: "secret",
})

// 키파일 기반
encrypted, err := filecrypto.Encrypt(data, filecrypto.EncryptOptions{
	KeyData: "<base64로-인코딩된-32바이트-키>",
})

// 복호화 (마커 바이트로 비밀번호/키파일 자동 감지)
plain, err := filecrypto.Decrypt(encrypted, filecrypto.DecryptOptions{
	Password: "secret",
})
```

### 자동 암호화

데이터 크기에 따라 표준/스트리밍 방식을 자동 전환합니다:

```go
encrypted, err := filecrypto.EncryptAuto(data, filecrypto.AutoEncryptOptions{
	Password:           "secret",
	AutoStreaming:       true,
	StreamingThreshold: 100 * 1024 * 1024, // 100MB (기본값)
})

// 복호화는 두 포맷 모두 자동 처리
plain, err := filecrypto.Decrypt(encrypted, filecrypto.DecryptOptions{
	Password: "secret",
})
```

### 스트리밍 암호화 / 복호화

`io.Reader` / `io.Writer`를 사용한 대용량 파일 처리:

```go
// 암호화
err := filecrypto.EncryptReader(src, dst, filecrypto.StreamEncryptOptions{
	Password:  "secret",
	ChunkSize: 64 * 1024, // 64KB (기본값)
})

// 복호화
err = filecrypto.DecryptReader(srcEnc, dstPlain, filecrypto.StreamDecryptOptions{
	Password: "secret",
})
```

### 파일 헬퍼

```go
// 파일 암호화 (항상 스트리밍 포맷으로 기록)
err := filecrypto.EncryptFileStream("plain.bin", "encrypted.bin", filecrypto.StreamEncryptOptions{
	Password: "secret",
})

// 파일 복호화 (표준/스트리밍 자동 감지)
err = filecrypto.DecryptFile("encrypted.bin", "decrypted.bin", filecrypto.DecryptOptions{
	Password: "secret",
})
```

### 키파일 관리

```go
// 키파일 생성
kf, err := filecrypto.GenerateKeyFile()
// kf.Key = base64로 인코딩된 32바이트 키

// 서버 측 검증을 위한 해시 계산
hash, err := filecrypto.ComputeKeyFileHash(kf.Key)

// 업로드된 키파일 파싱
parsed, err := filecrypto.ParseKeyFile(jsonBytes, filecrypto.Profile{})
```

### 감지 유틸리티

```go
t := filecrypto.DetectEncryptionType(data, filecrypto.Profile{})
// "password" | "keyfile" | "password-stream" | "keyfile-stream" | "unknown"

ok := filecrypto.IsEncryptedData(data, filecrypto.Profile{})
// true | false

isStream := filecrypto.IsStreamingEncryption(t)
// 스트리밍 포맷이면 true
```

### 진행률 추적

```go
enc, err := filecrypto.Encrypt(data, filecrypto.EncryptOptions{
	Password: "secret",
	OnProgress: func(p filecrypto.Progress) {
		fmt.Printf("%s: %d%%\n", p.Phase, p.Progress)
	},
})
```

### 에러 처리

```go
plain, err := filecrypto.Decrypt(encrypted, filecrypto.DecryptOptions{
	Password: "wrong",
})
if err != nil {
	if filecrypto.IsCryptoErrorCode(err, filecrypto.ErrInvalidPassword) {
		fmt.Println("비밀번호가 올바르지 않습니다")
	}
}
```

에러 코드: `ErrInvalidInput`, `ErrPasswordRequired`, `ErrKeyfileRequired`, `ErrInvalidPassword`, `ErrInvalidKeyfile`, `ErrInvalidEncryptedData`, `ErrEncryptionFailed`, `ErrDecryptionFailed`, `ErrUnsupportedFormat`

## 보안

### 스펙

| 구성 요소 | 값 |
|-----------|------|
| 알고리즘 | AES-256-GCM |
| 키 유도 | PBKDF2 (SHA-256, 100,000회 반복) |
| Salt | 16바이트 (암호화마다 랜덤 생성) |
| IV | 12바이트 (암호화마다 랜덤 생성) |
| Auth Tag | 16바이트 |
| 키 크기 | 256비트 (32바이트) |

### 파일 포맷

```
비밀번호 암호화 (표준):
=> [0x01] + [salt:16] + [iv:12] + [ciphertext + auth_tag:16]

키파일 암호화 (표준):
=> [0x02] + [iv:12] + [ciphertext + auth_tag:16]

비밀번호 암호화 (스트리밍):
=> [0x11] + [version:1] + [chunkSize:4 LE] + [salt:16] + [baseIV:12] + [chunks...]

키파일 암호화 (스트리밍):
=> [0x12] + [version:1] + [chunkSize:4 LE] + [baseIV:12] + [chunks...]

각 스트리밍 청크:
=> [chunkLength:4 LE] + [ciphertext + auth_tag:16]
```

### 참고 사항

- 매번 랜덤 IV/salt를 사용하므로 동일한 암호문이 생성되지 않습니다
- AES-GCM은 인증 암호화 방식입니다 (변조 감지 가능)
- 100,000회 PBKDF2 반복으로 브루트포스 공격에 강합니다
- 스트리밍 모드에서 청크별 독립 인증

## 브라우저 호환성

이 모듈은 [`@time-file/browser-file-crypto`](https://github.com/Time-File/browser-file-crypto)와 의도적으로 호환됩니다.

브라우저에서 암호화한 파일을 Go에서 복호화할 수 있고, Go에서 암호화한 파일을 브라우저에서 복호화할 수 있습니다. 와이어 포맷은 바이트 단위로 동일합니다.

## timefile-cli 연동

[`timefile-cli`](https://github.com/Time-File/timefile-cli)는 이 모듈을 사용하여 업로드 전 로컬에서 파일을 암호화합니다:

```bash
timefile upload secret.zip --crypto-password "my-pass"
timefile upload secret.zip --crypto-keyfile ./mykey.tfkey
```

## 테스트

이 저장소에는 세 가지 레이어의 테스트가 포함되어 있습니다:

1. **유닛 테스트** - 모든 모드의 표준 암호화/복호화 라운드트립
2. **결정론적 테스트** - 재현 가능한 바이트 수준 검증을 위한 고정 랜덤
3. **브라우저 상호운용 테스트** - WebCrypto 출력과의 크로스 런타임 벡터 테스트

```bash
go test ./...
go vet ./...
```

## 문서

- [암호화 & 복호화](./docs/encryption.md) - 핵심 API 레퍼런스
- [스트리밍](./docs/streaming.md) - 대용량 파일 처리
- [키파일 관리](./docs/keyfile.md) - 키파일 생성 및 사용
- [타입 감지](./docs/detection.md) - 암호화 타입 감지
- [에러 처리](./docs/errors.md) - 에러 코드 및 패턴
- [보안](./docs/security.md) - 암호학적 사양
- [와이어 포맷](./docs/compatibility.md) - 브라우저 호환 스펙
- [테스트](./docs/testing.md) - 테스트 가이드 및 벡터
- [변경 이력](./CHANGELOG.md)

## 라이선스

[MIT](./LICENSE)

---

<p align="center">
  <a href="https://timefile.co/ko">
    <strong>Made by timefile.co</strong>
  </a>
</p>
