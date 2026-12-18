---
title: "Installation"
description: "Binaries, Homebrew, Scoop, Linux packages and the container image."
icon: "download-simple"
weight: 200
toc: true
---

Every release is published on [GitHub](https://github.com/fernandezvara/certsfor/releases). Download the file for your OS and architecture and add it to a directory on your `PATH`.

To make the software easier to keep up to date it can also be installed with several package managers.

## Homebrew (macOS / Linux)

**Homebrew** is a package manager, initially created for macOS, that installs free and open-source software from the terminal. The Linux version can be used on the Windows Subsystem for Linux (WSL) too. See the [Homebrew instructions](https://brew.sh/) for help on installation and usage.

```bash
> # ensure you have brew installed on your machine
> brew tap backd-io/tap
> brew install cfd
```

## Scoop (Windows)

**Scoop** is a package manager for the Windows command line. It installs programs in your home directory by default, which keeps the required permissions to a minimum. See the [Scoop instructions](https://scoop.sh/) for help on installation and usage.

{{< hint note >}}
Adding a bucket requires some dependencies, like `git`, to be present on the system. If they are missing, Scoop asks for them.
{{< /hint >}}

```cmd
c:\Users\demo>scoop bucket add backd https://github.com/backd-io/scoop-bucket
c:\Users\demo>scoop install cfd
```

## RPM / DEB / APK (Linux)

Packages for Red Hat, Debian and Alpine (and other distributions using these package managers) are published with every release. There is no repository to add yet: download the right file from the [releases page](https://github.com/fernandezvara/certsfor/releases) and install it with your package manager. *A repository is on the roadmap.*

## Container image

```bash
docker pull ghcr.io/fernandezvara/cfd:latest
```

The image is built on `distroless/static`: it contains just the `cfd` binary and the CA certificates, **it has no shell**, and it runs as the non-root user `nonroot` (UID 65532). Mount a volume on the `.cfd` directory of its home to keep the configuration and the database: `/home/nonroot/.cfd` by default, or wherever `HOME` points. The [quick start](../quick-start/) has a ready-to-use command that runs the container as your own user.

{{< hint warning >}}
Older images (up to v0.2.x) were based on Alpine, ran as the user `cfd` and had `bash`. If you used `--entrypoint /bin/bash`, `/home/cfd/.cfd` or `bash` scripts, change them: commands are run directly (`docker run … cfd:latest create ca`) and the default home is now `/home/nonroot`.
{{< /hint >}}

## Verify the installation

```bash
cfd --help
```
