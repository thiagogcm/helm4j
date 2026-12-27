# Public API

`HelmClient` is the entry point. Threads can share a client, and there is nothing to close.

```java
var helm = HelmClient.create();
var result = helm.charts().lint(b -> b.chartPath(chartPath).strict(true));
```

## Client settings

Each client has its own settings, so one process can work with several clusters at the same time:

```java
var connection = ClusterConnection.apiServer(url, token, certificateAuthority);

var helm = HelmClient.create(o -> o.cluster(connection).storage(ReleaseStorage.configMaps()));
helm.releases("apps").list();
```

| Option    | Selects                                           | Without it                                                             |
| --------- | ------------------------------------------------- | ---------------------------------------------------------------------- |
| `cluster` | The Kubernetes cluster and the credentials for it | `KUBECONFIG` and the `HELM_KUBE*` environment variables, like the CLI  |
| `storage` | Where Helm keeps the releases                     | `HELM_DRIVER`, and otherwise Secrets                                   |
| `files`   | The repository and registry files                 | The files of the Helm CLI, which `HELM_*` environment variables select |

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

## Releases

`helm.releases("apps")` works in one namespace. `helm.releases()` uses the namespace of the kubeconfig context, and otherwise `default`. For a client without the [`cluster` option](#cluster), the `HELM_NAMESPACE` environment variable comes first.

```java
var apps = helm.releases("apps");

apps.install("web", Chart.repository("bitnami/nginx", "21.0.0"), o -> o
    .createNamespace()
    .values(Values.file(Path.of("values.yaml")).and(Map.of("replicaCount", 3)))
    .timeout(Duration.ofMinutes(2)));
```

| Method                          | Options            | Result                                                                               |
| ------------------------------- | ------------------ | ------------------------------------------------------------------------------------ |
| `install(name, chart, options)` | `InstallOptions`   | `Release`                                                                            |
| `upgrade(name, chart, options)` | `UpgradeOptions`   | `Release`                                                                            |
| `rollback(name, options)`       | `RollbackOptions`  | `Release`, the revision that the rollback creates                                    |
| `uninstall(name, options)`      | `UninstallOptions` | `Optional<ReleaseSummary>`, empty only for a missing release with `ignoreNotFound()` |
| `get(name, options)`            | `GetOptions`       | `Release`                                                                            |
| `computedValues(name, options)` | `GetOptions`       | `Map<String, Object>`, with the defaults of the chart                                |
| `history(name, options)`        | `HistoryOptions`   | `List<ReleaseSummary>`, oldest first                                                 |
| `list(options)`                 | `ListOptions`      | `List<ReleaseSummary>`, in every state                                               |
| `test(name, options)`           | `TestOptions`      | `List<TestRun>`, up to the first test that fails                                     |

### Options

Required values are parameters, and everything else is an option. Leave out the last parameter to accept every default.

These defaults shape a change of a release:

| Option            | Without it                                                                                          |
| ----------------- | --------------------------------------------------------------------------------------------------- |
| `waitMode`        | `WATCHER`: the call returns when the resources are ready                                            |
| `timeout`         | 5 minutes. The limit applies to each Kubernetes wait, such as one hook, not to the whole call       |
| `applyStrategy`   | `install` uses server-side apply. `upgrade` and `rollback` keep the strategy of the release         |
| `createNamespace` | A missing namespace is a failure                                                                    |
| `valuesPolicy`    | `upgrade` drops the values of the current revision if it supplies its own, and otherwise keeps them |
| `maxHistory`      | Helm keeps every revision                                                                           |

Options are ordinary code, so operations can share them:

```java
Consumer<DeployOptions<?>> careful = o -> o.rollbackOnFailure().timeout(Duration.ofMinutes(2));

apps.install("web", web, careful);
apps.upgrade("api", api, careful);
```

### Release data

`Release` holds a revision with its values, manifest, hooks, notes, and labels, so reading a release takes one call. `ReleaseSummary` leaves the content out. `values()` returns what the user supplied, and `computedValues` adds the defaults of the chart.

A test that fails is a result with the status `FAILED`. `test` throws only if it cannot run the tests to their end.

Helm4J applies resources with the field manager `helm`, like the Helm CLI, so both can manage the same release.

## Charts

`Chart` names a chart and tells how to fetch it. Each kind offers only the options that apply to it:

```java
Chart.local(Path.of("charts/web"));
Chart.repository("bitnami/nginx", "21.0.0");
Chart.repository("nginx", o -> o.repositoryUrl("https://charts.example.com"));
Chart.oci("oci://registry.example.com/charts/web", o -> o
    .version("1.4.0")
    .credentials(new Credentials("robot", token)));
```

| Subject      | Behavior                                                                                                                                                                                |
| ------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Version      | Without one, Helm takes the latest stable version. `includePreReleases()` also considers pre-releases, unless the version, tag, or digest already selects one                           |
| Credentials  | Only the host of the chart gets them. Other hosts, such as the registries of its dependencies, use the login that `registries().login(...)` saved                                       |
| Dependencies | `install`, `upgrade`, and `template` reject a chart that lacks a dependency it declares. `updateDependencies()`, or `dependencyUpdate(true)` for `template`, downloads the missing ones |

> [!WARNING]
> `passCredentialsToAllHosts()` sends the credentials to every host that the chart names. Use it only for charts that you trust.

### Values

`Values` combines maps, YAML text, and files. Helm merges them, and a later source wins over an earlier one:

```java
Values.file(Path.of("values.yaml")).and(Values.yaml(overrides)).and(Map.of("replicaCount", 3));
```

`null` removes a default value of the chart.

### Chart operations

The operations on charts, repositories, and registries take a request, either as a `Consumer<Builder>` or pre-built.

| Method             | Request                            | Result                         |
| ------------------ | ---------------------------------- | ------------------------------ |
| `searchRepository` | `SearchCharts`                     | `ListResult<RepoChartSummary>` |
| `searchHub`        | `SearchHub`                        | `ListResult<HubChartSummary>`  |
| `show`             | `ShowMode`, `Chart`, `ShowRequest` | `ShowResult`                   |
| `template`         | `TemplateRequest`                  | `TemplateResult`               |
| `lint`             | `LintRequest`                      | `LintResult`                   |
| `pull`             | `PullRequest`                      | `PullResult`                   |
| `push`             | `PushRequest`                      | `PushResult`                   |
| `packageChart`     | `PackageChartRequest`              | `PackageChartResult`           |
| `dependency`       | `DependencyRequest`                | `DependencyResult`             |

The rendered manifest of `template` includes hooks unless `disableHooks` is set. `dependency` performs `helm dependency list`.

## Repositories

| Method   | Request              | Result                              |
| -------- | -------------------- | ----------------------------------- |
| `add`    | `AddRepository`      | `AddRepositoryReport`               |
| `update` | `UpdateRepositories` | `ListResult<RepositoryUpdateEntry>` |
| `list`   | none                 | `ListResult<RepositorySummary>`     |
| `remove` | `RemoveRepository`   | `ListResult<String>`                |

`add` accepts a name that is already in use only with the same settings or with `forceUpdate(true)`. Helm4J and the Helm CLI share the repository file, and can change it at the same time.

## Registries

| Method   | Request          | Result           |
| -------- | ---------------- | ---------------- |
| `login`  | `RegistryLogin`  | `RegistryResult` |
| `logout` | `RegistryLogout` | `RegistryResult` |

## Version

`helm.version()` returns the versions of `libhelm4j`, Helm, and Go as `VersionInfo`.

## Results

Methods return immutable records. Charts and repositories return lists as `ListResult<T>`, which implements `Iterable<T>` and also provides `size()`, `isEmpty()`, `stream()`, and `first()`.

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
  apps.upgrade("web", chart);
} catch (HelmException failure) {
  switch (failure.reason()) {
    case OPERATION_IN_PROGRESS -> retryLater();
    case TIMEOUT -> report(failure.release().orElseThrow());
    default -> throw failure;
  }
}
```

Invalid arguments throw `NullPointerException` or `IllegalArgumentException` instead.

## Interrupts and threads

Operations block the calling thread until Helm is done. They suit virtual threads, because the native call runs in a platform thread of its own.

To cancel an operation, interrupt the thread that called it, for example with `Future.cancel(true)` or `ExecutorService.shutdownNow()`. Helm then stops waiting for the resources of the release and marks the release as failed. With `rollbackOnFailure()`, it still rolls back or uninstalls first. The operation throws `HelmException` with the reason `CANCELLED`, and the thread stays interrupted.

An interrupt has no effect on a request that Helm has already sent, such as a download or a change to a resource. The operation returns after that request.
