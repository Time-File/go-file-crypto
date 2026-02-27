# Testing Guide

## Included Test Layers

1. Unit tests for:
   - standard password/keyfile encrypt/decrypt
   - stream encrypt/decrypt
   - corruption and error code mapping
2. Deterministic tests with fixed randomness (`Rand` override)
3. Browser interoperability vector tests

## Browser Vector Flow

`scripts/generate_vectors.mjs` generates canonical vectors using Node WebCrypto:

```bash
node scripts/generate_vectors.mjs
```

Output file:

- `testdata/browser_vectors.json`

Go tests then verify both directions:

- decrypt browser-generated vectors
- encrypt in Go and compare exact bytes with browser vectors

## Run Checks

```bash
go test ./...
go vet ./...
```

## Why This Matters

Cross-runtime crypto interoperability is brittle when any of these differ:

- marker byte
- header layout
- endian
- chunk framing
- IV derivation

Vector tests ensure regressions are caught immediately.
