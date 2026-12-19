---
title: "Quick example"
description: "Create a CA, a server and a client certificate from templates, and automate it all."
icon: "list-checks"
weight: 200
toc: true
---

We have 3 template files prepared to create a CA, a server certificate and a client certificate.

{{< tabs >}}
{{< tab "ca.yaml" >}}
```yaml
dn:
  cn: ca.certsfor.dev
  c: ""
  l: ""
  o: ""
  ou: ""
  p: ""
  pc: ""
  st: ""
san: []
key: rsa:4096
exp: 730
client: false
```
{{< /tab >}}
{{< tab "server.yaml" >}}
```yaml
dn:
  cn: server
  c: ""
  l: ""
  o: ""
  ou: ""
  p: ""
  pc: ""
  st: ""
san: 
  - "server.certsfor.dev"
  - "192.168.192.168"
key: rsa:4096
exp: 365
client: false
```
{{< /tab >}}
{{< tab "client.yaml" >}}
```yaml
dn:
  cn: client
  c: ""
  l: ""
  o: ""
  ou: ""
  p: ""
  pc: ""
  st: ""
san: []
key: rsa:4096
exp: 365
client: true
```
{{< /tab >}}
{{< /tabs >}}

The `key` field takes one of the [supported algorithms](../../concepts/key-algorithms/#supported-algorithms), such as `rsa:4096` or `ecdsa:256`.

## Steps to create all the certificates

{{< steps >}}
1. **Get an empty template** if you need one: `cfd create template` writes a YAML file to fill in.
2. **Create the CA** from `ca.yaml`.
3. **Save the CA ID** in an environment variable.
4. **Create the server and client certificates** from their templates.
{{< /steps >}}

```bash
> cfd create ca -c ./ca.cer.pem -k ./ca.key.pem -f ./ca.yaml

CA Created. ID: '6b834a85-0ad2-4eeb-a148-e8d2eda4d8aa'
```

We just created a CA. Every CA is identified internally by an ID, so save it for future reference. For convenience, set it in an environment variable:

{{< tabs >}}
{{< tab "Linux / macOS" >}}
```bash
export CFD_CA_ID="6b834a85-0ad2-4eeb-a148-e8d2eda4d8aa"
```
{{< /tab >}}
{{< tab "Windows" >}}
```cmd
set CFD_CA_ID=6b834a85-0ad2-4eeb-a148-e8d2eda4d8aa
```
{{< /tab >}}
{{< /tabs >}}

Now create the server and client certificates:

```bash
> cfd create certificate -c ./server.cer.pem -k ./server.key.pem -b server.bundle.pem --pfx ./server.pfx -f ./server.yaml
> cfd create certificate -c ./client.cer.pem -k ./client.key.pem --pfx ./client.pfx -f ./client.yaml
```

Now all your certificates are ready to use:

```text
> dir
 Directory of C:\certificates

01/28/2022  07:57 AM             1,830 ca.cer.pem
01/28/2022  07:57 AM             3,272 ca.key.pem
01/28/2022  07:54 AM               130 ca.yaml
01/28/2022  08:06 AM             1,781 client.cer.pem
01/28/2022  08:06 AM             3,272 client.key.pem
01/28/2022  08:06 AM             5,375 client.pfx
01/28/2022  07:54 AM               120 client.yaml
01/28/2022  08:04 AM             3,583 server.bundle.pem
01/28/2022  08:04 AM             1,753 server.cer.pem
01/28/2022  08:04 AM             3,272 server.key.pem
01/28/2022  08:04 AM             5,359 server.pfx
01/28/2022  07:54 AM               121 server.yaml
```

List the certificates created:

```bash
> cfd list cert

┌─────────────────┬────────────────────┬─────────────────────────────┐
│ Common Name     │ Distinguished Name │ Expires In                  │
├─────────────────┼────────────────────┼─────────────────────────────┤
│ ca.certsfor.dev │ CN=ca.certsfor.dev │ 729 days (28/01/2024 06:57) │
│ client          │ CN=client          │ 364 days (28/01/2023 07:06) │
│ server          │ CN=server          │ 364 days (28/01/2023 07:04) │
└─────────────────┴────────────────────┴─────────────────────────────┘
```

## Fully automated

You can automate the whole certificate workflow to make it usable in any pipeline. This example creates a new CA and the server and client certificates, so an environment can be recreated from scratch with fresh certificates every time.

{{< tabs >}}
{{< tab "Linux / macOS" >}}
```bash
export CFD_CA_ID=`cfd create ca -c ./ca.cer.pem -k ./ca.key.pem -f ./ca.yaml -q`
```
{{< /tab >}}
{{< tab "Windows" >}}
In this example a temporary file is used.

```cmd
cfd create ca -c ./ca.cer.pem -k ./ca.key.pem -f ./ca.yaml -q>tmp.txt
set /P CFD_CA_ID=<tmp.txt
del tmp.txt
```
{{< /tab >}}
{{< /tabs >}}

Then create the server and client certificates:

```bash
> cfd create certificate -c ./server.cer.pem -k ./server.key.pem -b server.bundle.pem -f ./server.yaml
> cfd create certificate -c ./client.cer.pem -k ./client.key.pem -f ./client.yaml
```

{{< hint tip >}}
`-q` suppresses everything but the specified outputs, which makes the CA ID safe to capture from a script.
{{< /hint >}}
