# Public API

`HelmClient` is the application entry point. A client is safe to share across threads and should be closed with try-with-resources.

```java
try (var helm = HelmClient.create()) {
  var result = helm.charts().lint(b -> b.chartPath(chartPath).strict(true));
}
```

## Client creation

| Entry point                  | Use                                                           |
| ---------------------------- | ------------------------------------------------------------- |
| `HelmClient.create()`        | Load the first `HelmEngineProvider` found by `ServiceLoader`  |
| `HelmClient.create(options)` | Select a runtime ID and pass engine configuration             |
| `HelmClient.using(engine)`   | Use a supplied engine, usually in tests or alternate runtimes |

The bundled runtime ID is `native`. It ignores custom properties.

Set `kubeContext` to choose the kubeconfig context for all release operations and for `template`. Without it, Helm uses the `HELM_KUBECONTEXT` environment variable or the current context.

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

Requests without a `namespace` use the first one set by the `HELM_NAMESPACE` environment variable or the current kubeconfig context, and otherwise `default`. `install`, and `upgrade` with `install(true)`, create a missing namespace only with `createNamespace(true)`.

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

## Results and failures

Methods return typed records and throw on failure:

- `HelmConfigurationException` for invalid client or request configuration;
- `HelmCommandException` when Helm rejects or cannot complete an operation;
- `HelmRuntimeException` for provider, native library, FFM, or protocol failures.

All three extend `HelmException`. `HelmCommandException.failure()` carries a `HelmFailure` with message, stage, and operation fields.

Use `HelmResult.capture` when an explicit result is preferable:

```java
var result = HelmResult.capture(() -> helm.releases().status(request));
if (result.isOk()) {
  use(result.value());
} else {
  report(result.error());
}
```

`ListResult<T>` is immutable and implements `Iterable<T>`; it also provides `size()`, `isEmpty()`, `stream()`, and `first()`.
