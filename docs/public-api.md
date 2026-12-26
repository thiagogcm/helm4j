# Public API

`HelmClient` is the application entry point. A client is safe to share across threads and should be closed with try-with-resources.

```java
try (var helm = HelmClient.create()) {
  var result = helm.charts().lint(b -> b.chartPath(chartPath).strict(true));
}
```

## Client creation

| Entry point                  | Use                                                                 |
| ---------------------------- | ------------------------------------------------------------------- |
| `HelmClient.create()`        | Load the first runtime found, with the environment of the Helm CLI  |
| `HelmClient.create(options)` | Set the [client settings](#client-settings), inline or as an object |
| `HelmClient.using(engine)`   | Use a supplied engine, usually in tests or alternate runtimes       |

## Client settings

Each client has its own settings, so one process can work with several clusters at the same time:

```java
var connection = ClusterConnection.apiServer(url, token, certificateAuthority);

try (var helm = HelmClient.create(b -> b.cluster(connection).storage(ReleaseStorage.configMaps()))) {
  helm.releases().list(b -> b.namespace("apps"));
}
```

| Option     | Selects                                           | Without it                                                             |
| ---------- | ------------------------------------------------- | ---------------------------------------------------------------------- |
| `cluster`  | The Kubernetes cluster and the credentials for it | `KUBECONFIG` and the `HELM_KUBE*` environment variables, like the CLI  |
| `storage`  | Where Helm keeps the releases                     | `HELM_DRIVER`, and otherwise Secrets                                   |
| `files`    | The repository and registry files                 | The files of the Helm CLI, which `HELM_*` environment variables select |
| `runtime`  | The runtime provider, by ID                       | The first one that `ServiceLoader` finds. The bundled ID is `native`   |
| `property` | A setting of one specific runtime                 | The bundled runtime has none                                           |

### Cluster

`ClusterConnection` offers one factory method for each source of credentials:

| Method                             | Source                                                                     |
| ---------------------------------- | -------------------------------------------------------------------------- |
| `context(name)`                    | A context of the kubeconfig in `KUBECONFIG` or `~/.kube/config`            |
| `kubeconfig(file)`                 | A kubeconfig file                                                          |
| `kubeconfigContent(yaml)`          | A kubeconfig in memory, for example from a secret store                    |
| `apiServer(url, token)`            | An API server with a bearer token, such as the one of a service account    |
| `apiServer(url, token, authority)` | The same, with the PEM certificates of the cluster's certificate authority |

The kubeconfig methods use the current context unless you add the name of another one. A client in a pod needs no `cluster` option to use the service account of that pod.

With the `cluster` option, Helm ignores `HELM_NAMESPACE` and every `HELM_KUBE*` environment variable. Credentials from the environment therefore never reach a cluster that they do not belong to.

> [!WARNING]
> A kubeconfig can name files to read and commands to run for its credentials. Accept one only from a source that you trust. From any other source, use `apiServer`.

A client keeps the token that it was created with. When the token changes, create another client.

### Storage and files

`ReleaseStorage` is `secrets()`, `configMaps()`, or `sql(connectionString)` for a PostgreSQL database. Helm finds a release only in the storage that it was installed with.

`HelmFiles.in(directory)` puts all files below one directory, which separates the repositories and registry logins of a client from the Helm CLI and from other clients. Use `HelmFiles.builder()` to set single paths. For a registry without a login of its own, Helm also looks in the configuration of Docker.

## Namespaces

Every request-based operation has two overloads: a `Consumer<Builder>` for inline configuration and a pre-built request for reuse.

### Releases

| Method        | Request            | Result                     |
| ------------- | ------------------ | -------------------------- |
| `install`     | `InstallRelease`   | `Release`                  |
| `upgrade`     | `UpgradeRelease`   | `Release`                  |
| `uninstall`   | `UninstallRelease` | `UninstallReport`          |
| `status`      | `StatusRelease`    | `Release`                  |
| `rollback`    | `RollbackRelease`  | `RollbackReport`           |
| `history`     | `ReleaseHistory`   | `ListResult<HistoryEntry>` |
| `list`        | `ListReleases`     | `ListResult<Release>`      |
| `test`        | `TestRelease`      | `TestResult`               |
| `getAll`      | `GetRelease`       | `GetAllResult`             |
| `getValues`   | `GetRelease`       | `GetValuesResult`          |
| `getManifest` | `GetRelease`       | `GetManifestResult`        |
| `getHooks`    | `GetRelease`       | `GetHooksResult`           |
| `getNotes`    | `GetRelease`       | `GetNotesResult`           |
| `getMetadata` | `GetRelease`       | `GetMetadataResult`        |

Requests without a `namespace` use the one of the kubeconfig context, and otherwise `default`. For a client without the [`cluster` option](#cluster), the `HELM_NAMESPACE` environment variable comes first. `install`, and `upgrade` with `install(true)`, create a missing namespace only with `createNamespace(true)`.

These options shape every release change:

| Option          | Without it                                                                                    |
| --------------- | --------------------------------------------------------------------------------------------- |
| `waitMode`      | `WATCHER`: the call returns when the resources are ready                                      |
| `timeout`       | 5 minutes. The limit applies to each Kubernetes wait, such as one hook, not to the whole call |
| `applyStrategy` | `install` uses server-side apply. `upgrade` and `rollback` keep the strategy of the release   |
| `maxHistory`    | Helm keeps every revision                                                                     |

Helm4J applies resources with the field manager `helm`, like the Helm CLI, so both can manage the same release.

`list` returns releases in every state unless `states` selects some, for example `deployed`, `failed`, or `pending`. `history` returns the oldest revision first, and `max` keeps the latest ones.

### Charts

| Method             | Request                               | Result                         |
| ------------------ | ------------------------------------- | ------------------------------ |
| `searchRepository` | `SearchCharts`                        | `ListResult<RepoChartSummary>` |
| `searchHub`        | `SearchHub`                           | `ListResult<HubChartSummary>`  |
| `show`             | `ShowMode`, `ChartRef`, `ShowRequest` | `ShowResult`                   |
| `template`         | `TemplateRequest`                     | `TemplateResult`               |
| `lint`             | `LintRequest`                         | `LintResult`                   |
| `pull`             | `PullRequest`                         | `PullResult`                   |
| `push`             | `PushRequest`                         | `PushResult`                   |
| `packageChart`     | `PackageChartRequest`                 | `PackageChartResult`           |
| `dependency`       | `DependencyRequest`                   | `DependencyResult`             |

`ChartRef` distinguishes repository, OCI, and local charts:

```java
ChartRef.repo("bitnami/nginx");
ChartRef.repo("bitnami/nginx", "21.0.0");
ChartRef.oci("oci://registry.example.com/team/chart");
ChartRef.local(Path.of("charts/my-chart"));
```

A chart reference without a version resolves to the latest stable version. Set `includePreReleaseVersions` on `ChartSource` to let pre-releases count as the latest. It has no effect when the reference selects a version, including through an OCI tag or digest.

`install`, `upgrade`, and `template` reject a chart that lacks a dependency it declares. Set `dependencyUpdate(true)` to download the missing ones. The rendered manifest of `template` includes hooks unless `disableHooks` is set.

In `values`, `null` removes a default value of the chart.

Credentials, TLS, and repository lookup settings belong to `ChartSource`. Helm sends the credentials only to the host of `repositoryUrl` or, without one, to the host that the chart reference names. Other hosts, such as the registries of chart dependencies, use the credentials saved by `registries().login(...)`. Set `passCredentialsToAllHosts` to send them everywhere, and only for charts that you trust. `dependency` currently performs `helm dependency list`; build and update are not exposed by `DependencyRequest`.

### Repositories

| Method   | Request              | Result                              |
| -------- | -------------------- | ----------------------------------- |
| `add`    | `AddRepository`      | `AddRepositoryReport`               |
| `update` | `UpdateRepositories` | `ListResult<RepositoryUpdateEntry>` |
| `list`   | none                 | `ListResult<RepositorySummary>`     |
| `remove` | `RemoveRepository`   | `ListResult<String>`                |

`add` accepts a name that is already in use only with the same settings or with `forceUpdate(true)`. Helm4J and the Helm CLI share the repository file, and can change it at the same time.

### Registries and system

| Namespace      | Method    | Request          | Result           |
| -------------- | --------- | ---------------- | ---------------- |
| `registries()` | `login`   | `RegistryLogin`  | `RegistryResult` |
| `registries()` | `logout`  | `RegistryLogout` | `RegistryResult` |
| `system()`     | `version` | none             | `VersionInfo`    |

## Results

Methods return typed records. `ListResult<T>` is immutable and implements `Iterable<T>`; it also provides `size()`, `isEmpty()`, `stream()`, and `first()`.

## Failures

An operation that fails throws `HelmException`. Its `reason()` tells what a program can react to:

| Reason                  | Meaning                                                                      |
| ----------------------- | ---------------------------------------------------------------------------- |
| `RELEASE_NOT_FOUND`     | There is no release, or no revision, with the requested name or number       |
| `RELEASE_EXISTS`        | An `install` named a release that exists                                     |
| `OPERATION_IN_PROGRESS` | Another client is changing the same release                                  |
| `TIMEOUT`               | The resources of a release did not become ready in time                      |
| `CANCELLED`             | The calling thread was [interrupted](#interrupts-and-threads)                |
| `CLUSTER_UNREACHABLE`   | The Kubernetes API server cannot be reached                                  |
| `ACCESS_DENIED`         | The credentials for the cluster are missing or invalid, or lack a permission |
| `RUNTIME_UNAVAILABLE`   | The native library is missing or does not fit the platform                   |
| `OTHER`                 | Any other failure, which the message of Helm describes                       |

When a failed `install` or `upgrade` has already created a revision, `release()` returns it:

```java
try {
  helm.releases().upgrade(request);
} catch (HelmException failure) {
  switch (failure.reason()) {
    case OPERATION_IN_PROGRESS -> retryLater(request);
    case TIMEOUT -> report(failure.release().orElseThrow());
    default -> throw failure;
  }
}
```

Invalid arguments throw `NullPointerException` or `IllegalArgumentException` instead.

## Interrupts and threads

Operations block the calling thread until Helm is done. They suit virtual threads, because the native call runs in a platform thread of its own.

To cancel an operation, interrupt the thread that called it, for example with `Future.cancel(true)` or `ExecutorService.shutdownNow()`. Helm then stops waiting for the resources of the release and marks the release as failed. With `rollbackOnFailure(true)`, it still rolls back or uninstalls first. The operation throws `HelmException` with the reason `CANCELLED`, and the thread stays interrupted.

An interrupt has no effect on a request that Helm has already sent, such as a download or a change to a resource. The operation returns after that request.
