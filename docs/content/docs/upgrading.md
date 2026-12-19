---
title: "Upgrading"
description: "What changes when moving to a new version, and what to do about it."
icon: "arrow-up"
weight: 400
toc: true
---

## To v0.3.0

v0.3.0 modernizes `cfd` and its dependencies. It contains breaking changes.

### Badger database format

`cfd` now uses Badger v4. Its on-disk format is not compatible with Badger v1, used up to v0.2.x, and there is no migration tool. A database directory created by an older version cannot be opened by v0.3.0.

### ECDSA P-224 removed

`ecdsa:224` is no longer accepted: creating a CA or certificate with it fails (`400` on the API), and the interactive prompt no longer shows it. The Go constant `client.ECDSA224` was removed too. The reasons are in [Key algorithms](../concepts/key-algorithms/#ecdsa-p-224-removed-in-v030).

If you already have P-224 certificates, they are still readable and `cfd get` can still renew them (renewal keeps the existing key), but TLS clients written in Go, and most others, cannot use them. Create new ones with `ecdsa:256` or any other [supported algorithm](../concepts/key-algorithms/#supported-algorithms).

### Key usage of ECDSA certificates

Leaf certificates with an ECDSA key no longer include `keyEncipherment`, which only applies to RSA. Existing certificates keep their usage when renewed; create them again to get the corrected one. See [Key usage](../concepts/key-algorithms/#key-usage-depends-on-the-key-type).

### `cfd info certificate` and verification

When reading from a server (`--url`), a certificate that does not verify is now shown with a warning instead of making the command fail. Scripts that relied on the non-zero exit code for expired or untrusted certificates need to be adapted.

### Go packages

- `internal/certinfo` is now the public package `pkg/certinfo`, with structured data, a `context`-aware API and a verification result. The table rendering stays in the command line tool, and the `TimeFormat` field and the `Show` method of `CertInfo` are gone. See [Go packages](../go-packages/#certinfo).
- `client.ECDSA224` was removed, as explained above.

