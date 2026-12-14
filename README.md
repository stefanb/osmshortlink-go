# osmshortlink-go: Go module and command-line tool for creating, encoding & decoding of OpenStreetMap shortlinks

[![Go Reference](https://pkg.go.dev/badge/github.com/stefanb/osmshortlink-go.svg)](https://pkg.go.dev/github.com/stefanb/osmshortlink-go)
[![Test](https://github.com/stefanb/osmshortlink-go/actions/workflows/test.yml/badge.svg)](https://github.com/stefanb/osmshortlink-go/actions/workflows/test.yml)
[![golangci-lint](https://github.com/stefanb/osmshortlink-go/actions/workflows/golangci-lint.yml/badge.svg)](https://github.com/stefanb/osmshortlink-go/actions/workflows/golangci-lint.yml)
[![CodeQL](https://github.com/stefanb/osmshortlink-go/actions/workflows/codeql.yml/badge.svg)](https://github.com/stefanb/osmshortlink-go/actions/workflows/codeql.yml)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/stefanb/osmshortlink-go/badge)](https://securityscorecards.dev/viewer/?uri=github.com/stefanb/osmshortlink-go)
[![GitHub Release](https://img.shields.io/github/v/release/stefanb/osmshortlink-go)](https://github.com/stefanb/osmshortlink-go/releases/latest)

Specification: https://wiki.openstreetmap.org/wiki/Shortlink

## Usage

### Creating a link in Go

```go
package main

import "github.com/stefanb/osmshortlink-go"

func main() {
	shortlink, err := osmshortlink.Create(46.05141, 14.50604, 17)
	if err != nil {
		panic(err)
	}
	print(shortlink)
}
```

Prints: [`https://osm.org/go/0Ik3VNr8a-?m`](https://osm.org/go/0Ik3VNr8a-?m)

[Try it in Go playground](https://go.dev/play/p/mObcbRyGU9E)

### Command-line tool

```bash
$ osmshortlink
Usage: osmshortlink [latitude] [longitude] [zoom]
```

For example:

```bash
$ osmshortlink 46.05141 14.50604 17
https://osm.org/go/0Ik3VNr8a-?m
```

#### Installation

##### Download the pre-built binaries

Download the pre-built binaries for your platform from [latest release](https://github.com/stefanb/osmshortlink-go/releases/latest).

To verify a download, get `checksums.txt` and `checksums.txt.sigstore.json` from the same release. Check the signature of the checksums with [cosign](https://docs.sigstore.dev/cosign/system_config/installation/), then the archive against the checksums:

```bash
$ cosign verify-blob \
    --certificate-identity-regexp '^https://github\.com/stefanb/osmshortlink-go/\.github/workflows/goreleaser\.yml@refs/tags/v' \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com \
    --bundle checksums.txt.sigstore.json \
    checksums.txt
$ sha256sum --check --ignore-missing checksums.txt
```

Releases are also [immutable](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases), and GitHub attests the files of each one. With the [GitHub CLI](https://cli.github.com/) 2.81 or newer you can check that attestation, and that a downloaded archive is one of the attested files:

```bash
$ gh release verify --repo stefanb/osmshortlink-go
$ gh release verify-asset osmshortlink-go_Linux_x86_64.tar.gz --repo stefanb/osmshortlink-go
```

Both commands check the latest release. For another one, put its tag first, as in `gh release verify-asset v1.2.3 osmshortlink-go_Linux_x86_64.tar.gz`.

The attestation shows that an archive is the one published in the release. The cosign signature shows that the checksums come from the release workflow of this repository.

Releases up to v0.0.15 have neither the signature nor the attestation.

##### Install using Go

````bash
$ go install github.com/stefanb/osmshortlink-go/cmd/osmshortlink@latest
$ osmshortlink 46.05141 14.50604 17
https://osm.org/go/0Ik3VNr8a-?m
````

#### Run using Go without installing

````bash
$ go run github.com/stefanb/osmshortlink-go/cmd/osmshortlink@latest 46.05141 14.50604 17
https://osm.org/go/0Ik3VNr8a-?m
````

## Development

Run: `go run ./cmd/osmshortlink/main.go 46.05141 14.50604 17`

Testing: `go test -v -race -cover ./...`

Fuzz testing: `go test -fuzz=Fuzz_CreateDecodeShortLink -fuzztime=1m` (`-fuzz` has to match a single target; the other one is `Fuzz_DecodeMatchesReference`)
