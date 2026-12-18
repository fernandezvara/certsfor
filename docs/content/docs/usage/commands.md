---
title: "Commands"
description: "Every cfd command with its flags and examples."
icon: "terminal"
weight: 100
toc: true
---

`cfd` comes with integrated help (`cfd --help`, `cfd <command> --help`). This page has examples for when the command help is not enough.

Global flags:

| Flag | Explanation | Environment var | Required |
| ---- | ----------- | --------------- | :------: |
| `--config` | Config file location. (Default: `$HOME/.cfd/config.yaml`) | `CFD_CONFIG` | |
| `-q`, `--quiet` | Suppress the command output. (Default: `false`) | `CFD_QUIET` | |

## configfile

**Usage:** `cfd configfile`

By default, the tool comes configured with sane defaults to start working. If you are a solo developer, creating a configuration file is probably not needed.

The default configuration file is `$HOME/.cfd/config.yaml` and the default database is created in `$HOME/.cfd/db`. Use another configuration file with the global flag `--config`. All the options are described in [config.yaml](../../configuration/).

## create ca

Creates a new certificate authority from the answers received, interactively or from a template file. You can choose where to store the certificate file (`-c`, `--cert`) and its key (`-k`, `--key`).

Using template files, you can automate all certificate creation.

**Usage:** `cfd create ca [flags]`

| Flag | Explanation | Environment var | Required |
| ---- | ----------- | --------------- | :------: |
| `-c`, `--cert` | Where to store the CA certificate after its creation. | | |
| `-k`, `--key` | Where to store the key file. *Normally, you don't need this file*. | | |
| `-f`, `--file` | File with the answers in YAML format. | | |

{{< hint tip >}}
The CA ID identifies the group of certificates to use. It must be passed to the tool so operations are made with the right CA. It can be passed by:

- Flag: `--ca-id="your uuid"`
- Environment variable: `$CFD_CA_ID`
- Configuration file: `ca-id`
{{< /hint >}}

{{< hint danger >}}
**Do not share the CA key file.** It can be used to hijack TLS connections and read the traffic.
{{< /hint >}}

Key algorithms and their reasoning are described in [Key algorithms](../../concepts/key-algorithms/).

## create certificate

Certificate creation expects the same answers as the CA. The certificate is signed by the CA selected with `--ca-id`.

**Usage:** `cfd create certificate [flags]`

Aliases: `create certificate`, `create cert`

| Flag | Explanation | Environment var | Required |
| ---- | ----------- | --------------- | :------: |
| `-b`, `--bundle` | Bundle file location. Some services like [NGINX](https://nginx.org) use this kind of file. | | |
| `--ca-cert` | Where to store the CA certificate. | | |
| `--ca-id` | ID of the CA to interact with. | `CFD_CA_ID` | ✔ |
| `-c`, `--cert` | Where to store the certificate after its creation. | | |
| `-k`, `--key` | Where to store the key file. | | |
| `--pfx` | Where to store the certificate in PKCS#12 format. | | |
| `--pfx-password` | PFX file password. (Default: `changeit`) | | |
| `-f`, `--file` | File with the answers in YAML format. | | |

{{< hint note >}}
**Output to console.** Certificate, key, CA certificate, bundle and PFX files can be echoed to the console by using `out` or `stdout` as value.

Example: `cfd create cert -f ./template.yaml -c stdout`
{{< /hint >}}

## create template

Writes an empty certificate creation template as a YAML file.

**Usage:** `cfd create template [flags]`

| Flag | Explanation | Environment var | Required |
| ---- | ----------- | --------------- | :------: |
| `--ca` | The template is for a CA. | | |
| `-f`, `--file` | Where to store the template file in YAML format. If not provided it is requested interactively. | | |

## get certificate / get cert

Retrieves a certificate by its common name. This command returns the certificate stored in the database if it is still valid, or a new updated one.

By default, when a certificate is retrieved using the CLI, the CA renews it if the remaining time before its expiration is less than the given percentage of its lifetime.

**Usage:** `cfd get certificate [flags]`

| Flag | Explanation | Environment var | Required |
| ---- | ----------- | --------------- | :------: |
| `--ca-id` | ID of the CA to interact with. | `CFD_CA_ID` | ✔ |
| `--cn` | Common name of the certificate to retrieve. | | ✔ |
| `-c`, `--cert` | Where to store the certificate. | | |
| `-k`, `--key` | Where to store the key file. | | |
| `-b`, `--bundle` | Bundle file location. | | |
| `--ca-cert` | Where to store the CA certificate. | | |
| `--renew` | Time (expressed as a percentage of the lifetime) to decide if the certificate must be renewed. **(Default: 20)** | | |
| `--pfx` | Where to store the certificate in PKCS#12 format. | | |
| `--pfx-password` | PFX file password. (Default: `changeit`) | | |

{{< hint note >}}
**Output to console.** As in `create certificate`, use `out` or `stdout` as value to echo a file.

Example: `cfd get cert --ca-id <uuid> --cn <common-name> -c stdout`
{{< /hint >}}

## info certificate / info cert

Shows (friendly) information about a certificate. The certificate can come from a file, from the database (by common name) or from a **live TLS server**.

**Usage:** `cfd info certificate [flags]`

| Flag | Explanation | Environment var | Required |
| ---- | ----------- | --------------- | :------: |
| `--ca-id` | ID of the CA to interact with. | `CFD_CA_ID` | if `--cn` |
| `--cn` | Common name of the certificate to query. | | if `--ca-id` |
| `-f`, `--file` | Certificate file to read. | | |
| `-u`, `--url` | `host`, `host:port` or URL of the server to read the certificate from. The port defaults to 443. | | |
| `--insecure` | Skip the verification of the server certificate. (Only used with `--url`.) | | |
| `--timeout` | Timeout in seconds for the connection. (Only used with `--url`. Default: `5`.) | | |
| `--markdown` | Return the data formatted as Markdown. | | |
| `--csv` | Return the data as CSV. | | |

```bash
> # example
> cfd info cert --url www.google.com      
┌────────────────┬───────────────────────────────────────────────────────────────────┬──────────────────┬─────────────────────────────┬────────────────┬───────┐
│ Common Name    │ Distinguished Name                                                │ Not Before       │ Expires                     │ SANs           │ CA?   │
├────────────────┼───────────────────────────────────────────────────────────────────┼──────────────────┼─────────────────────────────┼────────────────┼───────┤
│ www.google.com │ CN=www.google.com,O=Google LLC,L=Mountain View,ST=California,C=US │ 19/01/2021 08:04 │ 63 days (13/04/2021 08:04)  │ www.google.com │ false │
│ GTS CA 1O1     │ CN=GTS CA 1O1,O=Google Trust Services,C=US                        │ 15/06/2017 00:00 │ 309 days (15/12/2021 00:00) │                │ true  │
└────────────────┴───────────────────────────────────────────────────────────────────┴──────────────────┴─────────────────────────────┴────────────────┴───────┘
```

{{< hint warning >}}
**Verification.** When reading from a server, `cfd` first makes a verified TLS connection. If the certificate does not verify (it is expired, signed by an unknown authority, or issued for another host name), `cfd` still reads and shows it, and prints a `WARNING: certificate verification failed: …` line with the reason on the error output, so you can inspect broken certificates. Before v0.3.0 the command failed instead. Network errors (DNS, connection refused, timeouts) and servers that do not speak TLS are still errors.
{{< /hint >}}

To read the same information from your own Go program, see [Go packages](../../go-packages/).

## list certificate / list certificates / list cert

Returns a list with all the certificates of the CA.

**Usage:** `cfd list certificate [flags]`

| Flag | Explanation | Environment var | Required |
| ---- | ----------- | --------------- | :------: |
| `--ca-id` | ID of the CA to interact with. | `CFD_CA_ID` | ✔ |
| `--csv` | Output as CSV. | | |
| `--md` | Output as Markdown. | | |

```bash
> # example
> cfd list cert
┌─────────────┬──────────────────────────────────────┬─────────────────────────────┐
│ Common Name │ Distinguished Name                   │ Expires In                  │
├─────────────┼──────────────────────────────────────┼─────────────────────────────┤
│ cert3       │ CN=cert3,OU=dev,O=CFD,ST=Madrid,C=ES │ 86 days (04/05/2021 00:08)  │
│ ca          │ CN=ca                                │ 361 days (02/02/2022 22:55) │
│ cert1       │ CN=cert1                             │ 86 days (04/05/2021 00:06)  │
│ cert2       │ CN=cert2                             │ 86 days (04/05/2021 00:07)  │
└─────────────┴──────────────────────────────────────┴─────────────────────────────┘
```

## start api

Starts `cfd` in daemon mode. This mode allows remote `cfd` clients, or simple calls (like `curl`), to use it.

**Usage:** `cfd start api`

{{< hint warning >}}
By default the API **does not have any security applied**. Create certificates to secure the communication in transit before using it beyond your own machine.
{{< /hint >}}

See the [API reference](../../distributed/api/) for the endpoints.

If you use a data store that allows high availability, you can run many instances that behave as one, normally behind a load balancer. When using custom certificates on the API servers you can proxy TCP traffic directly from the load balancer to keep the data encrypted point to point.

## start webserver

Starts a simple web server that serves files from the selected directory using a certificate selected by its common name. The CA ID and the common name are required to run this mode.

By default the web server serves the current directory, listens on all IPs on TCP port 8443, and renews the certificate when 20% of its lifetime remains.

**Usage:** `cfd start webserver [flags]`

| Flag | Explanation | Environment var | Required |
| ---- | ----------- | --------------- | :------: |
| `--ca-id` | ID of the CA to interact with. | `CFD_CA_ID` | ✔ |
| `--cn` | Common name of the certificate to use. | | ✔ |
| `--root` | Directory with the files to serve. (Default: `.`) | | |
| `--listen` | `IP:port` where the content is served. (Default: `0.0.0.0:8443`) | | |
| `--renew` | Time (expressed as a percentage of the lifetime) to decide if the certificate must be renewed. **(Default: 20)** | | |

## status

**Usage:** `cfd status`

Checks that the service is usable. In local mode it opens the database and makes a simple test. In remote mode, as an API client, it makes a request to the API and shows the versions on both sides.
