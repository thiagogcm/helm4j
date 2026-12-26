# Architecture

Helm4j separates its public Java API from runtime implementations. Applications depend on the client; the client discovers an engine through `ServiceLoader`; the bundled engine crosses the FFM boundary into Helm's Go SDK.

```mermaid
architecture-beta
    group java(cloud)[Java SDK]

    service app(internet)[Application] in java
    service client(server)["helm4j-client"] in java
    service model(database)["helm4j-model"] in java
    service spi(server)["helm4j-spi"] in java
    service runtime(server)["helm4j-runtime-native"] in java
    service bridge(disk)[libhelm4j]
    service helm(cloud)[Helm v4 SDK]

    app:R --> L:client
    client:B --> T:model
    client:R --> L:spi
    runtime:T --> B:spi
    runtime:R --> L:bridge
    bridge:R --> L:helm
```

## Modules

| Project                 | JPMS module                      | Responsibility                                                               |
| ----------------------- | -------------------------------- | ---------------------------------------------------------------------------- |
| `helm4j-model`          | `dev.nthings.helm4j.model`       | Requests, results, client settings, and exceptions                           |
| `helm4j-spi`            | `dev.nthings.helm4j.spi`         | `HelmEngine`, provider discovery contract, and five domain gateways          |
| `helm4j-client`         | `dev.nthings.helm4j`             | `HelmClient`, options, result capture, and namespace clients                 |
| `helm4j-runtime-native` | `dev.nthings.helm4j.runtime.ffm` | FFM bindings, JSON mapping, native library lookup, and the `native` provider |
| `helm4j-samples`        | `dev.nthings.helm4j.samples`     | Runnable offline, network, and cluster examples                              |
| `libhelm4j`             | Native shared library            | cgo exports and operation packages built against Helm v4                     |

The model has no client, native, or JSON dependency. Both the client and runtime depend on the SPI, so another engine can replace the native provider without changing application code.

## Provider lifecycle

`HelmClient.create()` selects the first discovered `HelmEngineProvider`. `HelmClientOptions.runtime(id)` selects a provider by ID; the bundled provider ID is `native`. `HelmClient.using(engine)` bypasses discovery for tests or custom runtimes.

The client owns its engine and is `AutoCloseable`. Namespace clients are created once and delegate to the engine's release, chart, repository, registry, and system gateways.

## Native call path

For each operation, the native runtime:

1. maps a model request to a JSON option object, which the Go side rejects if it holds an unknown member;
2. calls a generated jextract binding with UTF-8 data;
3. lets `libhelm4j` execute the matching Helm SDK action;
4. decodes the JSON envelope into public model records.

Go errors and recovered panics return structured error envelopes. Java maps command failures to `HelmCommandException` and bridge failures to `HelmRuntimeException`.

The model module is not opened to Jackson. Only runtime-private payload records are reflectively deserialized.

## Native library lookup

The FFM runtime searches for `libhelm4j.so` in this order:

1. `-Dhelm4j.library.path=<file-or-directory>`;
2. `libhelm4j/libhelm4j.so` under the working directory;
3. each `java.library.path` entry;
4. the platform loader path, such as `LD_LIBRARY_PATH`.

The current build and smoke test target Linux. The repository does not yet package native libraries into published artifacts.

## GraalVM native image

`helm4j-runtime-native` carries its own [reachability metadata](https://www.graalvm.org/latest/reference-manual/native-image/metadata/), so applications do not need to supply any for Helm4j. The file is in `META-INF/native-image/dev.nthings.helm4j/helm4j-runtime-native/` and registers:

| Section      | Content                                                 | Changes when                                   |
| ------------ | ------------------------------------------------------- | ---------------------------------------------- |
| `foreign`    | One entry for each distinct signature in the C bindings | An export adds a new parameter or result shape |
| `reflection` | The constructors of the private JSON payload records    | A payload record is added, renamed, or removed |

Update the file in the same change. A missing entry works on the JVM and fails only inside a native image.

A native image flattens modules onto the class path. Applications must therefore build it with `--enable-native-access=ALL-UNNAMED`. The image loads `libhelm4j.so` at run time through the same [lookup order](#native-library-lookup) as the JVM.

## Client settings

The client consumes `runtime` during [discovery](#provider-lifecycle) and passes the other [client settings](public-api.md#client-settings) to the provider as `HelmEngineConfig`. A provider must reject a cluster, storage, or file setting that it cannot honor, because it decides which releases an operation changes.

`libhelm4j` keeps no client. The native provider sends the settings with every operation, next to the options of the request, and Go builds a new Helm environment from them. Two things outlive an operation:

- the files that `HelmFiles` or the environment names; and
- one connection pool for each SQL connection string and namespace, because Helm cannot close the pool that it opens.

For a client with a `cluster` setting, `libhelm4j` creates the Kubernetes clients itself instead of through Helm's settings, which always mix in environment variables. It keeps the API discovery of such a cluster in memory for one operation.

## Tests

| Recipe              | Scope                                                                   | Needs                                 |
| ------------------- | ----------------------------------------------------------------------- | ------------------------------------- |
| `just go-test`      | Go operations against an API server that only stores releases           | Go                                    |
| `just test`         | The Java API through the native library, without a cluster              | A built `libhelm4j.so`                |
| `just cluster-test` | The Java API on a kind cluster, checked with `kubectl` and the Helm CLI | A kind cluster, `kubectl`, and `helm` |

`just cluster-test <name>` takes the kubeconfig from kind, so the tests cannot reach any other cluster. The name defaults to `helm4j`, the cluster of `just dev-env`. CI runs all three.
