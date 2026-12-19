---
title: "API"
description: "The cfd REST API: create CAs and certificates and retrieve them, with curl and Go examples."
icon: "plugs-connected"
weight: 100
toc: true
---

`cfd` comes with a simple REST API so other programs can use it. Start it with [`cfd start api`](../../usage/commands/#start-api); from Go you can use the [`pkg/client`](../../go-packages/#client) package, which the examples below use.

{{< hint warning >}}
By default the API **does not have any security applied**. Configure the `tls` section of the [configuration file](../../configuration/) before exposing it.
{{< /hint >}}

## Key types

Certificates are created with RSA or ECDSA keys. On a certificate request, set `key` to the short code of the algorithm you need:

| Short code | Algorithm |
| ---------- | --------- |
| `rsa:2048` | RSA |
| `rsa:3072` | RSA |
| `rsa:4096` | RSA |
| `ecdsa:256` | ECDSA (P-256) |
| `ecdsa:384` | ECDSA (P-384) |
| `ecdsa:521` | ECDSA (P-521) |

Other values are rejected with `400`. The reasoning behind this list, including why `rsa:1024` and `ecdsa:224` are not accepted, is in [Key algorithms](../../concepts/key-algorithms/).

## Create CA

```
POST /v1/ca
```

{{< tabs >}}

{{< tab "Request" >}}

**Body**

```json
{
    "dn": {
        "cn": "myca",
        "c": "ES",
        "l": "MyLocality",
        "o": "MyOrganization",
        "ou": "MyOU",
        "p": "MyProvince",
        "pc": "00000",
        "st": "MyStreet"
    },
    "san": [
        "www.example.com",
        "192.168.1.1"
    ],
    "key": "rsa:4096",
    "exp": 90,
    "client": false
}
```

{{< /tab >}}
{{< tab "Responses" >}}

| Code | Description |
| ---- | ----------- |
| 201  | CA created successfully |
| 400  | Request does not meet the requirements |


**Body**

```json
{
    "key": "BASE64 string",
    "certificate": "BASE64 string",
    "request": {
        "dn": {
            "cn": "myca",
            "c": "ES",
            "l": "MyLocality",
            "o": "MyOrganization",
            "ou": "MyOU",
            "p": "MyProvince",
            "pc": "00000",
            "st": "MyStreet"
        },
        "san": [
            "www.example.com",
            "192.168.1.1"
        ],
        "key": "rsa:4096",
        "exp": 90,
        "client": false
    },
    "ca_id":"a600097f-d860-4f53-9269-28f1b8bd15b8"
}
```

{{< /tab >}}
{{< tab "Curl" >}}

```bash
curl -X POST -d '{
    "dn": {
        "cn": "myca",
        "c": "ES",
        "l": "MyLocality",
        "o": "MyOrganization",
        "ou": "MyOU",
        "p": "MyProvince",
        "pc": "00000",
        "st": "MyStreet"
    },
    "san": [
        "ca.example.com",
        "192.168.1.1"
    ],
    "key": "rsa:4096",
    "exp": 90,
    "client": false
}' https://api.certsfor.dev:8443/v1/ca
{"key":"BASE64","certificate":"BASE64","ca_certificate":"BASE64",
"request":{"dn":{"cn":"myca","c":"ES","l":"MyLocality","o":"MyOrganization","ou":"MyOU",
"p":"MyProvince","pc":"00000","st":"MyStreet"},"san":["ca.example.com","192.168.1.1"],
"key":"rsa:4096","exp":90,"client":false},"ca_id":"a600097f-d860-4f53-9269-28f1b8bd15b8"}
```

{{< /tab >}}
{{< tab "Go" >}}

```go
package main

import (
	"fmt"

	"github.com/fernandezvara/certsfor/pkg/client"
)

func main() {

	cli, err := client.New("api.certsfor.dev:8443", "", "", "", true)
	if err != nil {
		panic(err)
	}

	request := client.APICertificateRequest{
		DN: client.APIDN{
			CN: "myca",
			C:  "ES",
			L:  "MyLocality",
			O:  "MyOrganization",
			OU: "MyOU",
			P:  "MyProvince",
			PC: "00000",
			ST: "MyStreet",
		},
		SAN: []string{
			"ca.example.com",
			"192.168.1.1",
		},
		Key:            "rsa:4096",
		ExpirationDays: 90,
		Client:         false,
	}

	caCert, err := cli.CACreate(request)
	if err != nil {
		panic(err)
	}

    fmt.Println(caCert.CAID)
	fmt.Println(string(caCert.Certificate))
}
```

{{< /tab >}}
{{< /tabs >}}

## Create/Update Certificate

```
PUT /v1/ca/:caid:/certificates/:common-name:
```

{{< hint warning >}}
Updating a certificate does not renew it, **it makes a new key pair from scratch**. Be careful not to overwrite certificates by mistake: the common name is used as the ID.

Renewal is done by retrieving the certificate, which keeps the workflow simple.

**The CA certificate cannot be updated**: the call fails with the HTTP error code Conflict (409). CA certificates are always stored as `ca`.
{{< /hint >}}

{{< tabs >}}

{{< tab "Request" >}}

**Body**

```json
{
    "dn": {
        "cn": "service1",
        "c": "ES",
        "l": "MyLocality",
        "o": "MyOrganization",
        "ou": "MyOU",
        "p": "MyProvince",
        "pc": "00000",
        "st": "MyStreet"
    },
    "san": [
        "service1.example.com",
        "192.168.1.2"
    ],
    "key": "ecdsa:521",
    "exp": 90,
    "client": false
}
```

{{< /tab >}}
{{< tab "Responses" >}}

| Code | Description |
| ---- | ----------- |
| 200  | Certificate created / updated successfully |
| 400  | Request does not meet the requirements |
| 409  | Updating the certificate will overwrite the CA certificate, so it's not permitted |

**Body**

```json
{
    "key": "BASE64 string",
    "certificate": "BASE64 string",
    "request": {
        "dn": {
            "cn": "service1",
            "c": "ES",
            "l": "MyLocality",
            "o": "MyOrganization",
            "ou": "MyOU",
            "p": "MyProvince",
            "pc": "00000",
            "st": "MyStreet"
        },
        "san": [
            "service1.example.com",
            "192.168.1.2"
        ],
        "key": "ecdsa:521",
        "exp": 90,
        "client": false
    }
}
```

{{< /tab >}}
{{< tab "Curl" >}}

```bash
curl -X PUT -d '{
    "dn": {
        "cn": "service1",
        "c": "ES",
        "l": "MyLocality",
        "o": "MyOrganization",
        "ou": "MyOU",
        "p": "MyProvince",
        "pc": "00000",
        "st": "MyStreet"
    },
    "san": [
        "service1.example.com",
        "192.168.1.2"
    ],
    "key": "ecdsa:521",
    "exp": 90,
    "client": false
}' https://api.certsfor.dev:8443/v1/ca/a600097f-d860-4f53-9269-28f1b8bd15b8/certificates/service1
{"key":"BASE64","certificate":"BASE64","ca_certificate":"BASE64",
"request":{"dn":{"cn":"service1","c":"ES","l":"MyLocality","o":"MyOrganization","ou":"MyOU",
"p":"MyProvince","pc":"00000","st":"MyStreet"},"san":["service1.example.com","192.168.1.2"],
"key":"ecdsa:521","exp":90,"client":false}}
```

{{< /tab >}}
{{< tab "Go" >}}

```go
package main

import (
	"fmt"

	"github.com/fernandezvara/certsfor/pkg/client"
)

func main() {

	cli, err := client.New("api.certsfor.dev:8443", "", "", "", true)
	if err != nil {
		panic(err)
	}

	requestService1 := client.APICertificateRequest{
		DN: client.APIDN{
			CN: "service1",
			C:  "ES",
			L:  "MyLocality",
			O:  "MyOrganization",
			OU: "MyOU",
			P:  "MyProvince",
			PC: "00000",
			ST: "MyStreet",
		},
		SAN: []string{
			"service1.example.com",
			"192.168.1.2",
		},
		Key:            "ecdsa:521",
		ExpirationDays: 90,
		Client:         false,
	}

	cert, err := cli.CertificateCreate("a600097f-d860-4f53-9269-28f1b8bd15b8", "service1", requestService1)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(cert.Certificate))

}
```

{{< /tab >}}
{{< /tabs >}}

## Get Certificate

```
GET /v1/ca/:caid:/certificates/:common-name:?renew=XX
```

{{< hint note >}}
Renewal is done automatically when retrieving, to keep the workflow simple. If `renew` is not specified, the certificate is renewed when 20% or less of its lifetime remains.

To retrieve the CA certificate use `ca` as the common name.
{{< /hint >}}

{{< tabs >}}

{{< tab "Request" >}}

**Parameters**

| Parameter | Description |
| --------- | ----------- |
| renew  | *(optional)* Percent of time used to calculate if the certificate needs to be renewed. If the threshold is met, the certificate will be auto-renewed and returned on the response. **(default: 20)** |


{{< /tab >}}
{{< tab "Responses" >}}

| Code | Description |
| ---- | ----------- |
| 200  | Certificate retrieved successfully |
| 404  | Certificate not found |

**Body**

```json
{
    "key": "BASE64 string",
    "certificate": "BASE64 string",
    "request": {
        "dn": {
            "cn": "service1",
            "c": "ES",
            "l": "MyLocality",
            "o": "MyOrganization",
            "ou": "MyOU",
            "p": "MyProvince",
            "pc": "00000",
            "st": "MyStreet"
        },
        "san": [
            "service1.example.com",
            "192.168.1.2"
        ],
        "key": "ecdsa:521",
        "exp": 90,
        "client": false
    }
}
```

{{< /tab >}}
{{< tab "Curl" >}}

##### Basic Usage

```bash
curl https://api.certsfor.dev:8443/v1/ca/a600097f-d860-4f53-9269-28f1b8bd15b8/certificates/service1
{"key":"BASE64","certificate":"BASE64","ca_certificate":"BASE64",
"request":{"dn":{"cn":"service1","c":"ES","l":"MyLocality","o":"MyOrganization","ou":"MyOU",
"p":"MyProvince","pc":"00000","st":"MyStreet"},"san":["service1.example.com","192.168.1.2"],
"key":"ecdsa:521","exp":90,"client":false}}
```

##### Save files

```bash
# certificate
curl -X GET https://api.certsfor.dev:8443/v1/ca/a600097f-d860-4f53-9269-28f1b8bd15b8/certificates/service1 \
  | jq '.certificate' -r | base64 -d > cert.crt


# key
curl -X GET https://api.certsfor.dev:8443/v1/ca/a600097f-d860-4f53-9269-28f1b8bd15b8/certificates/service1 \
  | jq '.key' -r | base64 -d > key.crt
```

{{< /tab >}}
{{< tab "Go" >}}

```go
package main

import (
	"fmt"

	"github.com/fernandezvara/certsfor/pkg/client"
)

func main() {

	cli, err := client.New("api.certsfor.dev:8443", "", "", "", true)
	if err != nil {
		panic(err)
	}

	var cert client.Certificate

	cert, err = cli.CertificateGet("a600097f-d860-4f53-9269-28f1b8bd15b8", "service1", 20)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(cert.CACertificate))
	fmt.Println(string(cert.Certificate))
	fmt.Println(string(cert.Key))

}
```

{{< /tab >}}
{{< /tabs >}}

## Status

```
GET /status
```

{{< tabs >}}

{{< tab "Request" >}}

**Parameters**

There are not parameters for this endpoint.

{{< /tab >}}
{{< tab "Responses" >}}

| Code | Description |
| ---- | ----------- |
| 200  | API is ok |
| 500  | There is an error on the API |

**Body**

```json
{
    "version":"0.1"
}
```

{{< /tab >}}
{{< tab "Curl" >}}

##### Basic Usage

```bash
curl https://api.certsfor.dev:8443/status
{"version":"0.1"}
```

{{< /tab >}}
{{< tab "Go" >}}

```go
package main

import (
	"fmt"

	"github.com/fernandezvara/certsfor/pkg/client"
)

func main() {

	cli, err := client.New("api.certsfor.dev:8443", "", "", "", true)
	if err != nil {
		panic(err)
	}

    status, err := cli.Status()
	if err != nil {
		panic(err)
	}

	fmt.Println(status.Version)

}
```

{{< /tab >}}
{{< /tabs >}}
