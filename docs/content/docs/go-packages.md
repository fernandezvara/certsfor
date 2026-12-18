---
title: "Go packages"
description: "Use certsfor from your own Go programs: read certificates and call the API."
icon: "package"
weight: 350
toc: true
---

`certsfor` is also a Go module. Two public packages can be imported from your own programs:

```bash
go get github.com/fernandezvara/certsfor@latest
```

| Package | Purpose |
| ------- | ------- |
| `pkg/certinfo` | Read X.509 certificates from a TLS server, a PEM file or PEM bytes, and get their data. |
| `pkg/client` | Client of the [REST API](../distributed/api/). |

## certinfo

`certinfo` returns data and does no rendering, so it has no dependencies on the command line tool. (Printing tables is done by `cfd`.)

### Reading a TLS server

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/fernandezvara/certsfor/pkg/certinfo"
)

func main() {

	info, err := certinfo.NewFromURLContext(context.Background(), "www.example.com", certinfo.Options{
		Timeout: 5 * time.Second,
	})
	if err != nil {
		// DNS, connection, timeout or "not a TLS server" errors
		panic(err)
	}

	cert, _ := info.Certificate() // the leaf certificate
	fmt.Println(cert.Subject)
	fmt.Println("issuer:     ", cert.Issuer)
	fmt.Println("serial:     ", cert.Serial)
	fmt.Println("fingerprint:", cert.Fingerprint) // SHA-256 of the DER encoding
	fmt.Println("expires:    ", cert.NotAfter, "days left:", cert.DaysLeft(time.Now()))
	fmt.Println("SANs:       ", cert.DNSNames, cert.IPAddresses)

	if err := info.VerifyError(); err != nil {
		fmt.Println("certificate does not verify:", err)
	}
}
```

The address can be `host`, `host:port` or a URL; the port defaults to 443 and the server name for SNI is taken from the host.

### A bad certificate is data, not an error

`NewFromURLContext` first makes a **verified** handshake. If only the verification fails (expired certificate, unknown issuer, host name mismatch, incomplete chain), it connects again without verification, returns the certificates, and reports the reason through `VerifyError()`. That is what a monitoring tool needs: you can still read the expiry date of a certificate that is already broken.

Errors are reserved for the cases where there is nothing to read: DNS failures, refused connections, timeouts, and servers that do not speak TLS (`certinfo.ErrNoTLSConnection`).

| `Options` field | Meaning |
| --------------- | ------- |
| `Timeout` | Limit for the whole operation. Default 5 seconds. The `context` can cancel it earlier. |
| `Insecure` | Do not verify at all. `VerifyError()` is then always `nil`. |
| `RootCAs` | Pool used to verify the chain, for example the CA created with `cfd`. Default: the system roots. |

### Reading files and bytes

```go
info, err := certinfo.NewFromFile("./server.cer.pem")
info, err = certinfo.NewFromBytes(pemBytes)

for _, c := range info.Summaries() { // every certificate, in order
	fmt.Println(c.CommonName, c.Fingerprint, c.Expired(time.Now()))
}
```

`info.Certificates()` returns the raw `*x509.Certificate` values when you need something not included in the summary.

{{< hint note >}}
`certinfo` moved from `internal/certinfo` to `pkg/certinfo` in v0.3.0, which is what makes it importable. `NewFromURL(uri, timeoutSeconds, insecure)` is kept for compatibility, but it takes no `context`: prefer `NewFromURLContext`.
{{< /hint >}}

## client

`pkg/client` wraps the endpoints of the [REST API](../distributed/api/): create a CA, create or update a certificate, get a certificate and ask for the status. The API page has a Go example for each endpoint.
