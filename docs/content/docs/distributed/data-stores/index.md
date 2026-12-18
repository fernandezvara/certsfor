---
title: "Data stores"
description: "Where cfd keeps its data: Badger for a single server, Firestore for high availability."
icon: "database"
weight: 200
toc: true
---

`cfd` stores CAs and certificates in a data store, selected with `db.type` in the [configuration file](../../configuration/). Two drivers are available.

| Driver | `db.type` | Good for | High availability |
| ------ | --------- | -------- | :---------------: |
| [Badger](#badger) | `badger` | Workstations and a single API server | No |
| [Firebase / Firestore](#firebase-firestore) | `firestore` | Teams with several API servers | Yes |

## Badger

[Badger](https://github.com/dgraph-io/badger) is the default database driver for `cfd`. It is an embeddable, fast key-value database written in Go.

Use it on a local development machine for simplicity: you do not need to change the configuration to start using it. If you can live with just one server for the API, this setup is reliable enough for a moderate number of clients.

**Backup**: copy the full content of the database directory.

**Restore**: copy the backup back and start the service.

{{< hint note >}}
Stop the service before a backup or a restore: Badger *locks its data files*, so the process would normally fail otherwise.
{{< /hint >}}

{{< hint warning >}}
Since v0.3.0 `cfd` uses Badger v4, whose on-disk format is **not compatible** with the databases created by earlier versions (Badger v1). An existing database directory cannot be opened by the new version. See [Upgrading](../../upgrading/#badger-database-format).
{{< /hint >}}

### Configuration

All the configuration resides in the `config.yaml` file (or whatever name you chose).

{{< hint note >}}
`type` must be set to `badger`.

`connection` is the directory where the data is stored.
{{< /hint >}}

```yaml
db:
  connection: /your_home_directory/.cfd/db
  type: badger
```

## Firebase (Firestore)

[firebase](https://firebase.google.com/) is a backend service by Google that helps building applications.

Firebase has generous limits on its free plan so unless you are creating a big amount of certificates it will remain free *(you need to store more than 1Gb of data, write more than 20.000 docs/day or read more than 50.000 docs/day to pass the limits)*. Review firebase [pricing](https://firebase.google.com/pricing) to get full information.

{{< hint tip >}}
This database allows high availability, so you can run several API servers that work with the same storage (usually behind a load balancer).
{{< /hint >}}

### Database creation

- First, you need to register in Firebase; if you have a Google account, it will be a straight forward step.

- Go to the Console, and you will be prompted with a 'Create a new Project', click it. A wizard will guide you in the process.

- **Select a project name.**

![Step 1. Select a project name](firestore-1.png)

- **Add Analytics if you think you will need them**

If you select to use analytics, you will be asked for the project to use or set up a new one. *Refer to the Analytics documentation.*

![Step 2. Analytics needed?](firestore-2.png)

- **Wait a few moments to project creation**

![Step 3. Project Creation](firestore-3.png)

- **Go 'Cloud Firestore', Then press 'Create database'**

![Step 4. Create database](firestore-4.png)

- **Select 'Start in production mode' to secure the datastore from guests**

![Step 5. Production mode](firestore-5.png)

- **Select a location near to you.** *This cannot be changed later*

![Step 6. Location](firestore-6.png)

- **Database is created. Go to Project Settings**

![Step 7. Go to project settings](firestore-7.png)

- **Get the Firebase Admin SDK file**
  - Go to 'Service Accounts'
  - Press 'Generate new private key'
  - Save the file downloaded which will be used to identify your cfd client. Called something like `project-name-firebase-admin-sdk.json`

![Step 8. Select a project name](firestore-8.png)

### Configuration

All configuration resides on the `config.yaml` file (or whatever other name you selected).

{{< hint note >}}
`type` must be set to `firestore`.

`connection` is the file with the Firebase Admin SDK credentials (the one you downloaded from the service account configuration in the Firebase Console).
{{< /hint >}}

```yaml
db:
  connection: /path/to/project-name-firebase-admin-sdk.json
  type: firestore
```
