---
title: "Key algorithms"
description: "The supported key types, how to choose one, and why some algorithms are not offered."
icon: "key"
weight: 100
toc: true
---

`cfd` creates the key pair of every CA and certificate with the algorithm you choose, either in the interactive prompt or with the `key` field of a template or an API request.

## Supported algorithms

| Short code | Algorithm | Notes |
| ---------- | --------- | ----- |
| `rsa:2048` | RSA, 2048 bits | Smallest RSA size offered. Works everywhere. |
| `rsa:3072` | RSA, 3072 bits | |
| `rsa:4096` | RSA, 4096 bits | Default choice of the interactive prompt. Slowest to generate. |
| `ecdsa:256` | ECDSA, curve P-256 | Small keys, fast. Supported by every modern TLS stack. |
| `ecdsa:384` | ECDSA, curve P-384 | |
| `ecdsa:521` | ECDSA, curve P-521 | |

{{< hint tip >}}
On a certificate request, set `key` to the short code you need.
{{< /hint >}}

## How to choose

- **When in doubt, use `ecdsa:256` or `rsa:4096`.** ECDSA P-256 gives strong security with small, fast keys and is accepted by every current browser, operating system and TLS library. RSA is the safe choice for old software and devices.
- **Check your consumers.** Some old appliances, Java versions or embedded devices only understand RSA. If a client fails the handshake with an ECDSA certificate, switch that certificate to RSA.
- **Do not mix up the CA with the leaf.** The CA key is long lived and signs everything else, so it deserves the stronger choice (`rsa:4096`, `ecdsa:384`); the certificates it signs can use whatever their consumers support.

## Why some algorithms are not offered

Not offering an algorithm is a decision, not an omission. These are the ones removed or never offered, and the reasons.

### RSA 1024 and smaller

A 1024-bit RSA key provides about 80 bits of security, which is considered within reach of well-resourced attackers. NIST stopped allowing 1024-bit RSA for signatures from 2014 (SP 800-131A), and public CAs and browsers do not accept such keys. There are also practical attacks against implementations of 1024-bit keys (for instance CVE-2017-7526). The smallest size `cfd` creates is 2048 bits.

### ECDSA P-224 (removed in v0.3.0)

`ecdsa:224` used to be offered. It was removed in v0.3.0 for these reasons:

- **It does not work with TLS in practice.** Go's `crypto/tls` does not use P-224 certificates: a server presenting a P-224 certificate fails the handshake with `tls: handshake failure` (we tested it). The signature schemes of TLS 1.3 ([RFC 8446](https://www.rfc-editor.org/rfc/rfc8446#section-4.2.3)) only define ECDSA with P-256, P-384 and P-521, and the CA/Browser Forum Baseline Requirements allow only those three curves. A certificate whose whole purpose is to be used in TLS, but that common clients refuse, is a trap: it fails late, at connection time, not when you create it.
- **It buys nothing.** P-224 offers about 112 bits of security, the same as RSA 2048, with no advantage in compatibility. P-256 has equally small keys and a higher security level (about 128 bits).

If you had a certificate or a CA created with `ecdsa:224`, see [Upgrading](../../upgrading/).

## Key usage depends on the key type

Certificates created with `cfd` carry a *key usage* extension that says what the key may be used for. It depends on the algorithm:

| Key | Key usage of the certificate |
| --- | ---------------------------- |
| RSA | `digitalSignature`, `keyEncipherment` |
| ECDSA | `digitalSignature` |

`keyEncipherment` is for RSA key transport (encrypting the session secret with the server key). ECDSA keys cannot do that, and [RFC 5480](https://www.rfc-editor.org/rfc/rfc5480#section-3) says it must not be present in certificates with an ECDSA key. Before v0.3.0 `cfd` set `keyEncipherment` on ECDSA certificates too, which strict validators can reject. Since v0.3.0 it is only set for RSA keys.

The *extended* key usage is derived from the request, as before: `serverAuth` when there are host names, IPs or URIs, `clientAuth` for client certificates and `emailProtection` when there are email addresses.

{{< hint note >}}
A certificate keeps its key usage when `cfd` renews it. Certificates created before v0.3.0 keep the old usage until you create them again (the *Create/Update Certificate* call of the [API](../../distributed/api/), or a new `cfd create certificate`).
{{< /hint >}}
