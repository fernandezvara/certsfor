---
title: "Documentation"
description: "What certsfor.dev (cfd) is, and where to find things."
icon: "house"
weight: 1
toc: true
---

`cfd` is an easy certificate management tool for development environments, for Linux, Windows and macOS. Whether you are a solo developer on a workstation or a distributed team with many stations and servers, it lets you manage multiple certificate authorities (CA) without hassle, and automate different environments or servers without manual steps or magical flags that make you lose time when some detail is missing.

{{< hint warning >}}
`cfd` is meant for **development and internal environments**. Certificates signed by your own CA are only trusted by the machines where you install that CA. Never share the CA key file, and never use `cfd` to replace a public CA on the internet.
{{< /hint >}}

## Where to start

| I want to… | Go to |
|---|---|
| Create my first CA and certificate in a few minutes | [Quick start](getting-started/quick-start/) |
| Install the binary, a package or the container | [Installation](getting-started/installation/) |
| Look up a command and its flags | [Commands](usage/commands/) |
| Automate a whole environment with templates | [Quick example](usage/example/) |
| Choose a key algorithm | [Key algorithms](concepts/key-algorithms/) |
| Run the REST API for a team | [API](distributed/api/) and [Data stores](distributed/data-stores/) |
| Tune the configuration file | [config.yaml](configuration/) |
| Use certsfor from my own Go program | [Go packages](go-packages/) |
| Move from an older version | [Upgrading](upgrading/) |

## What you get

- **Zero configuration.** The database lives in `$HOME/.cfd` and everything works out of the box.
- **One binary.** Linux, Windows, macOS and FreeBSD, with packages and a minimal container image.
- **Multiple CAs,** each identified by an ID, to model one trust domain per environment.
- **Templates.** Keep the answers in a YAML file and recreate certificates in a pipeline.
- **Several output formats:** PEM certificates and keys, bundles and PKCS#12 files.
- **Certificate inspection** from a file, the database or a live TLS endpoint.
- **A REST API** and a Go client for distributed teams.
