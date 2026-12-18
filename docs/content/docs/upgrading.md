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

`cfd` now uses Badger v4. Its on-disk format is **not compatible** with Badger v1, used up to v0.2.x, and there is **no migration tool**: a database directory created by an older version cannot be opened by v0.3.0.

Pick the option that fits you:

- **Start a new database.** Point `db.connection` to a new directory (or move the old `$HOME/.cfd/db` away) and create the CAs and certificates again. For development environments this is usually what you want, since certificates are cheap to recreate (see [Quick example](../usage/example/)), and your templates make it a few commands.
- **Keep the old data.** Keep running a v0.2.x binary against the old directory for as long as you need it.
- **Firestore users are not affected,** the stored data is the same.

{{< hint warning >}}
Back up the old database directory before the first run of v0.3.0 with the same `db.connection`. Badger fails to open it, but a copy is cheap insurance.
{{< /hint >}}

### ECDSA P-224 removed

`ecdsa:224` is no longer accepted: creating a CA or certificate with it fails (`400` on the API), and the interactive prompt no longer shows it. The Go constant `client.ECDSA224` was removed too. The reasons are in [Key algorithms](../concepts/key-algorithms/#ecdsa-p-224-removed-in-v030).

If you already have P-224 certificates, they are still readable and `cfd get` can still renew them (renewal keeps the existing key), but TLS clients written in Go, and most others, cannot use them. Create new ones with `ecdsa:256` or any other [supported algorithm](../concepts/key-algorithms/#supported-algorithms).

### Key usage of ECDSA certificates

Leaf certificates with an ECDSA key no longer include `keyEncipherment`, which only applies to RSA. Existing certificates keep their usage when renewed; create them again to get the corrected one. See [Key usage](../concepts/key-algorithms/#key-usage-depends-on-the-key-type).

### `cfd info certificate` and verification

When reading from a server (`--url`), a certificate that does not verify is now shown with a warning instead of making the command fail. Scripts that relied on the non-zero exit code for expired or untrusted certificates need to be adapted.

### Container image

The image is now based on `distroless/static`:

- It has **no shell and no `bash`**: run `cfd` directly, `docker run … ghcr.io/fernandezvara/cfd:latest create ca`.
- It runs as the non-root user `nonroot` (UID 65532), and the default home directory is `/home/nonroot` (it was `/home/cfd`). That directory is only accessible by that user: to run the container as your own user, set `HOME` to another path and mount your data there, as the quick start shows.
- The image no longer sets `CFD_CONFIG`, so the configuration file is wherever `$HOME/.cfd/config.yaml` points. The other `CFD_*` variables are unchanged.

See the [quick start](../getting-started/quick-start/) for the exact command.

### Go packages

- `internal/certinfo` is now the public package `pkg/certinfo`, with structured data, a `context`-aware API and a verification result. The table rendering stays in the command line tool, and the `TimeFormat` field and the `Show` method of `CertInfo` are gone. See [Go packages](../go-packages/#certinfo).
- `client.ECDSA224` was removed, as explained above.

### Dependencies

`io/ioutil`, `mitchellh/go-homedir` and `mitchellh/mapstructure` (archived) are replaced by the standard library and `go-viper/mapstructure/v2`, `firebase.google.com/go` moves to `v4`, and the duplicated `go-pretty` versions are unified. None of these change how you use `cfd`.
