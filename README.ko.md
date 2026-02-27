# go-file-crypto

`@time-file/browser-file-crypto`와 포맷 호환되는, 의존성 없는 Go 파일 암호화 모듈입니다.

## 주요 특징

- 브라우저와 동일한 마커/헤더/청크 포맷 호환
- AES-256-GCM
- PBKDF2-SHA256 (100,000회)
- 패스워드 모드 + 키파일 모드
- 대용량용 스트리밍 암복호화
- 표준/스트리밍 자동 감지 복호화
- 키파일 생성/파싱/해시 유틸
- Go 1.24+ 표준 라이브러리만 사용

## 설치

```bash
go get github.com/Time-File/go-file-crypto
```

## 빠른 사용 예시

```go
enc, err := filecrypto.Encrypt(data, filecrypto.EncryptOptions{
	Password: "secret",
})

dec, err := filecrypto.Decrypt(enc, filecrypto.DecryptOptions{
	Password: "secret",
})
```

## 스트리밍 예시

```go
err := filecrypto.EncryptReader(src, dst, filecrypto.StreamEncryptOptions{
	Password:  "secret",
	ChunkSize: 64 * 1024,
})
```

## 호환 스펙

- 상세 포맷: [docs/compatibility.md](docs/compatibility.md)
- API 문서: [docs/api.md](docs/api.md)
- 테스트/벡터: [docs/testing.md](docs/testing.md)

## 테스트

```bash
go test ./...
go vet ./...
```

## 라이선스

MIT
