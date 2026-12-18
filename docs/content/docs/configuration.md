---
title: "config.yaml"
description: "The configuration file and the environment variables that override it."
icon: "gear-six"
weight: 300
toc: true
---

The configuration file configures several parts of the tool and the service. For a solo developer the default configuration is enough.

By default it is stored in `$HOME/.cfd/config.yaml`. Use another file with `--config` or `$CFD_CONFIG`.

## Default file

```yaml
api:
  addr: 127.0.0.1:8080
  enabled: false
  log:
    access:
    - stdout
    debug: false
    error:
    - stderr
ca-id: ""
db:
  connection: /home/<username>/.cfd/db
  type: badger
tls:
  ca: ""
  certificate: ""
  force: false
  key: ""
  require_client_certificate: false
```

## Options

| Key | Environment var | Description | Default value |
| --- | --------------- | ----------- | ------------- |
| `api.addr` | `CFD_API_ADDR` | *(string)* `IP:port` where the *client connects* (if enabled) or the *API listens*. | `127.0.0.1:8080` |
| `api.enabled` | `CFD_API_ENABLED` | *(boolean)* Whether the client connects to a `cfd` API instead of using a local database. | `false` |
| `api.log.access` | `CFD_LOG_ACCESS` | *(list of strings)* API only. Where to write the access log. | `stdout` |
| `api.log.error` | `CFD_LOG_ERROR` | *(list of strings)* API only. Where to write the error log. | `stderr` |
| `api.log.debug` | `CFD_LOG_DEBUG` | *(boolean)* API only. Write the debug log. | `false` |
| `ca-id` | `CFD_CA_ID` | *(string)* If you use just one CA from the service in client mode, the UUID of the CA to use. Overridden by the `--ca-id` flag. | `""` |
| `db.connection` | `CFD_DB_CONNECTION` | *(string)* Connection string of the data store. See [data stores](../distributed/data-stores/). | `$HOME/.cfd/db` |
| `db.type` | `CFD_DB_TYPE` | *(string)* Data store driver: `badger` or `firestore`. | `badger` |
| `tls.ca` | `CFD_TLS_CA` | *(string)* CA certificate file used to connect to the API (client mode) or to serve it. | `""` |
| `tls.certificate` | `CFD_TLS_CERT` | *(string)* Certificate file used to connect to the API (client mode) or to serve it. | `""` |
| `tls.key` | `CFD_TLS_KEY` | *(string)* Key file used to connect to the API (client mode) or to serve it. | `""` |
| `tls.force` | `CFD_TLS_FORCE` | *(boolean)* If no certificates are set the client uses plain `http`. When the API is served with a certificate trusted by the system, this setting connects with `https` instead. | `false` |
| `tls.require_client_certificate` | `CFD_TLS_CLIENT_CERT` | *(boolean)* API only. Require clients to present a certificate (mutual TLS). | `false` |

{{< hint tip >}}
Environment variables take precedence over the file, which makes them the natural way to configure the [container image](../getting-started/installation/#container-image).
{{< /hint >}}
