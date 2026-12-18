# certsfor.dev (cfd)

[![Release](https://img.shields.io/github/release/fernandezvara/certsfor.svg?style=for-the-badge)](https://github.com/fernandezvara/certsfor/releases/latest)
[![GitHub all releases](https://img.shields.io/github/downloads/fernandezvara/certsfor/total?style=for-the-badge)](https://github.com/fernandezvara/certsfor/releases/latest)
[![Software License](https://img.shields.io/badge/license-MIT-brightgreen.svg?style=for-the-badge)](/LICENSE)
[![Build status](https://img.shields.io/github/actions/workflow/status/fernandezvara/certsfor/release.yml?style=for-the-badge)](https://github.com/fernandezvara/certsfor/actions/workflows/release.yml)
[![Go Doc](https://img.shields.io/badge/godoc-reference-blue.svg?style=for-the-badge)](https://pkg.go.dev/github.com/fernandezvara/certsfor)
![Coveralls github](https://img.shields.io/coveralls/github/fernandezvara/certsfor?style=for-the-badge)

Easy certificate management tool for development environments for Linux, Windows and macOS. While you are a solo developer in your workstation or distributed team of developers with many stations and servers.

Manage multiple CA without hassle. Automate different environments or servers without manual steps or magical flags that can make you lose too much time if some detail is missing.

## Quick start

```bash
> cfd create ca
CA Created. ID: '2f36810e-5ef3-4bc0-9d19-cdf1d944e38d'

> CFD_CA_ID="2f36810e-5ef3-4bc0-9d19-cdf1d944e38d" cfd create certificate -c ./my-cert.crt -k ./my-cert-key.crt
Certificate Created.
```

Binaries for Linux, Windows, macOS and FreeBSD are on the [releases page](https://github.com/fernandezvara/certsfor/releases). They are also available with Homebrew, Scoop, deb/rpm/apk packages and as a container image (`ghcr.io/fernandezvara/cfd`).

## Key algorithms

RSA (2048, 3072, 4096 bits) and ECDSA (P-256, P-384, P-521). Weaker or unsupported algorithms are deliberately not offered: see [why](https://www.certsfor.dev/docs/concepts/key-algorithms/).

## Go packages

- `pkg/certinfo` reads certificates from a TLS server, a file or bytes (expiry, SANs, issuer, fingerprint and verification result).
- `pkg/client` is the client of the `cfd` REST API.

```bash
go get github.com/fernandezvara/certsfor@latest
```

## Upgrading to v0.3.0

v0.3.0 has breaking changes: a new database format (Badger v4, no migration), ECDSA P-224 removed and a new container image. Read the [upgrade notes](https://www.certsfor.dev/docs/upgrading/) first.

## Documentation

Full documentation: [https://www.certsfor.dev](https://www.certsfor.dev). The sources are in [`docs/`](docs/) (Hugo with the [hugodoks](https://github.com/fernandezvara/hugodoks) theme); see [CONTRIBUTING.md](CONTRIBUTING.md) to build them.
