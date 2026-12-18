---
title: "Quick start"
description: "Create your first CA and your first certificate with cfd."
icon: "rocket-launch"
weight: 100
toc: true
---

## Get cfd

{{< tabs >}}
{{< tab "Binary" >}}
Download the binary for your system from the [releases page](https://github.com/fernandezvara/certsfor/releases) and put it on your `PATH`. Package managers (Homebrew, Scoop, deb, rpm, apk) are described in the [installation guide](../installation/).
{{< /tab >}}
{{< tab "Docker" >}}
The image is minimal (it has no shell) and `cfd` keeps its configuration and database in `~/.cfd`. This shell function runs the container as **your own user**, with `~/.cfd` and the current directory mounted, so the files it creates belong to you. Use it in place of the `cfd` command in the rest of this page:

```bash
# local directory for the configuration and the default database
mkdir -p $HOME/.cfd

cfd() {
  docker run --rm -it --user "$(id -u):$(id -g)" -e HOME=/cfd \
    -v "$HOME/.cfd:/cfd/.cfd" -v "$PWD:/work" -w /work \
    ghcr.io/fernandezvara/cfd:latest "$@"
}

cfd --help
```

Files you pass with `-c ./ca.crt` or `-f ./ca.yaml` are read from and written to the current directory.
{{< /tab >}}
{{< /tabs >}}

{{< hint note >}}
**Persistence.** A directory is created in your home directory (`$HOME/.cfd`) where the configuration and the default database are stored. If you switch between the binary and docker, mount that same directory and everything behaves the same.
{{< /hint >}}

{{< hint tip >}}
Drop the `-t` (use `-i`) from the function when you capture the output in a script, for example `CFD_CA_ID=$(cfd create ca -f ca.yaml -q)`: without a terminal there are no interactive prompts, and the output has no carriage returns.
{{< /hint >}}

## Create your first CA interactively

```bash
> cfd create ca
✔ Common Name: myca
✔ Country (optional): 
✔ Province (optional): 
✔ Locality (optional): 
✔ Postal Code (optional): 
✔ Street (optional): 
✔ Organization (optional): MyOrg
✔ Organizational Unit (optional): Dev
✔ Hosts and IPs. (blank if finish): localhost
✔ Hosts and IPs. (blank if finish): 127.0.0.1
✔ Hosts and IPs. (blank if finish): ca.test.cfd.local
✔ Hosts and IPs. (blank if finish): 172.16.1.2
✔ Hosts and IPs. (blank if finish): 
✔ Expires in (days): 365
Use the arrow keys to navigate: ↓ ↑ → ← 
? Key Algorithm: 
↑   RSA (4096 bytes)
    ECDSA (EC-256)
    ECDSA (EC-384)
  ▸ ECDSA (EC-521)

CA Created. ID: '2f36810e-5ef3-4bc0-9d19-cdf1d944e38d'
```

Not sure which key algorithm to pick? See [Key algorithms](../../concepts/key-algorithms/).

The ID printed at the end identifies this CA. Keep it: every operation on its certificates needs it.

## Create your first certificate

```bash
> CFD_CA_ID="2f36810e-5ef3-4bc0-9d19-cdf1d944e38d" cfd create certificate -c ./my-cert.crt -k ./my-cert-key.crt
✔ Common Name: cert1
✔ Country (optional): 
✔ Province (optional): 
✔ Locality (optional): 
✔ Postal Code (optional): 
✔ Street (optional): 
✔ Organization (optional): MyOrg
✔ Organizational Unit (optional): Dev
✔ Hosts and IPs. (blank if finish): cert1.test.cfd.local
✔ Hosts and IPs. (blank if finish): 172.16.1.3
✔ Hosts and IPs. (blank if finish): 
✔ Expires in (days): 90
✔ RSA (4096 bytes)


Certificate Created.

> cat ./my-cert.crt 
-----BEGIN CERTIFICATE-----
MIID0DCCxxxxxxxxXXXXXXXXxxxxxxxxXXXXXXXXxxxxxxxxXXXXXXXXxxxxxxxx
................................................................
S4mpl3S4mpl3S4mpl3S4mpl3S4mpl3=
-----END CERTIFICATE-----
```

## Next steps

{{< pagelink "/docs/usage/example" >}}

{{< pagelink "/docs/usage/commands" >}}
