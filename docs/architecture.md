# Architecture

Helm4J is one Java module on top of one native library. The Java module holds the public API and calls the library. The library runs Helm's Go SDK inside the Java process.

```mermaid
architecture-beta
    group java(server)[Java process]

    service app(internet)[Application] in java
    service helm4j(server)["helm4j"] in java
    service bridge(disk)[libhelm4j with the Helm SDK] in java
    service cluster(cloud)[Kubernetes]
    service charts(database)[Repositories and registries]

    app:R --> L:helm4j
    helm4j:R --> L:bridge
    bridge:R --> L:cluster
    bridge:B --> T:charts
```

## Structure

| Project          | Responsibility                                                               |
| ---------------- | ---------------------------------------------------------------------------- |
| `helm4j`         | The module `dev.nthings.helm4j`: the public API and the calls to the library |
| `libhelm4j`      | The native library: three C functions and the operations on top of Helm v4   |
| `helm4j-natives` | A JAR with the [native library](#native-library) for one platform            |
| `helm4j-samples` | Runnable offline, network, and cluster examples                              |

The Java module exports four packages:

| Package                         | Content                                         |
| ------------------------------- | ----------------------------------------------- |
| `dev.nthings.helm4j`            | `HelmClient`, its settings, and `HelmException` |
| `dev.nthings.helm4j.release`    | Operations on releases                          |
| `dev.nthings.helm4j.chart`      | Operations on charts                            |
| `dev.nthings.helm4j.repository` | Chart repositories and logins to OCI registries |

`HelmClient` and the types that it returns, such as `Releases`, are interfaces, so an application can replace them in its own tests. Their only implementation is in the package `dev.nthings.helm4j.internal`, which the module does not export.

The operations of `libhelm4j` are in Go packages below `internal`:

| Package      | Responsibility                                                                    |
| ------------ | --------------------------------------------------------------------------------- |
| `rpc`        | The [call](#native-call-path): JSON, log lines, cancellation, and failure reasons |
| `helm`       | The connection to the cluster, registries, and files, and how to fetch a chart    |
| `release`    | Operations on releases                                                            |
| `chart`      | Operations on charts                                                              |
| `repository` | Operations on repositories and registries                                         |
| `helmtest`   | An API server and charts for tests                                                |

## Native call path

`libhelm4j` exports three C functions. An operation is a name and a JSON document, so a new operation or option does not change the C interface.

| Function                                  | Purpose                                                                |
| ----------------------------------------- | ---------------------------------------------------------------------- |
| `helm4j_call(number, operation, request)` | Runs an operation, such as `release.install`, and returns its response |
| `helm4j_cancel(number)`                   | Ends the waits of the running call with this number                    |
| `helm4j_free(response)`                   | Releases a response                                                    |

```mermaid
sequenceDiagram
    participant Caller as Calling thread
    participant Worker as Platform thread
    participant Go as libhelm4j
    Caller->>Worker: operation, JSON request
    Worker->>Go: helm4j_call(number, ...)
    opt Caller is interrupted
        Caller->>Go: helm4j_cancel(number)
        Go->>Go: End the wait and record the failure
    end
    Go-->>Worker: JSON response
    Worker-->>Caller: Result or HelmException
```

The two documents have these members:

| Document | Member    | Content                                                                                    |
| -------- | --------- | ------------------------------------------------------------------------------------------ |
| Request  | `client`  | The [settings of the client](#client-settings)                                             |
| Request  | `debug`   | Whether Java wants log lines below a warning                                               |
| Request  | `request` | The request of the operation, such as the name of a release, a chart, and the options      |
| Response | `result`  | The result of the operation, if it has one                                                 |
| Response | `failure` | The reason, the message, and the release that the failure left behind, instead of a result |
| Response | `log`     | The log lines of Helm for this call, which Java passes to its logger                       |

The table of operations is in `libhelm4j/main.go`. Package `rpc` decodes the request, runs the operation, turns a panic into a failure, and gives each error its [reason](public-api.md#failures).

The two sides share the names of the members, so an option needs no mapping code:

- Jackson writes the private fields of an options class, and Go decodes them into a struct with the same names.
- Go encodes a result, and Jackson creates the public record with the same components.

Each side rejects a member that the other one does not know, so a name that differs fails at the first use.

## Logging

Helm4J logs through the `System.Logger` named `dev.nthings.helm4j`, which needs no dependency. The JDK sends it to `java.util.logging`, unless the application adds a bridge such as `slf4j-jdk-platform-logging` or `log4j-jpl`. The log lines of Helm and the warnings of the Kubernetes API server arrive in the same logger, and lines below a warning only when its level is `DEBUG`.

## Native library

The JAR of `helm4j-natives` contains `libhelm4j.so` for one platform, and its classifier names that platform:

| Platform     | Classifier      |
| ------------ | --------------- |
| Linux x86-64 | `linux-x86_64`  |
| Linux arm64  | `linux-aarch64` |

The library needs glibc 2.34 or newer, which Debian 12, Ubuntu 22.04, and RHEL 9 have. Alpine Linux is not supported, because [its C library cannot load a Go library at run time](https://github.com/golang/go/issues/54805).

Creating the first client loads the library, which stays loaded until the process ends, because the Go runtime inside it cannot be unloaded. The system loads a library only from a file, so Helm4J copies it from the JAR to the temporary directory of Java and deletes the file after loading it. This takes about 0.3 seconds.

Two system properties change this:

| Property              | Use it                                                                                       |
| --------------------- | -------------------------------------------------------------------------------------------- |
| `helm4j.library.path` | To load your own file instead of the one in the JAR, for example to skip the copy            |
| `java.io.tmpdir`      | When the process cannot write to `/tmp`, or the system does not allow executable files there |

If the library is missing or does not load, `HelmClient.create` throws a `HelmException` with the reason `RUNTIME_UNAVAILABLE`.

## GraalVM native image

The `helm4j` JAR carries its own [reachability metadata](https://www.graalvm.org/latest/reference-manual/native-image/metadata/), so applications do not need to supply any for Helm4j. The file is in `META-INF/native-image/dev.nthings.helm4j/helm4j/` and registers:

| Section      | Content                                                              | Changes when                                     |
| ------------ | -------------------------------------------------------------------- | ------------------------------------------------ |
| `foreign`    | The signatures of the three C functions                              | The C interface changes                          |
| `reflection` | The fields of options classes and the constructors of result records | One of these types is added, renamed, or removed |
| `resources`  | The native library                                                   | Its path in the JAR changes                      |

Update the file in the same change. A missing entry works on the JVM and fails only inside a native image.

A native image flattens modules onto the class path. Applications must therefore build it with `--enable-native-access=ALL-UNNAMED`.

With `helm4j-natives` on the class path, the image contains the library and needs no other file. For a smaller image, leave `helm4j-natives` out and name the library with `helm4j.library.path` at run time.

## Client settings

`libhelm4j` keeps no client. Java sends the [client settings](public-api.md#client-settings) with every operation, next to the options of the request, and Go builds a new Helm environment from them. Two things outlive an operation:

- the files that `HelmFiles` or the environment names; and
- one connection pool for each SQL connection string, because Helm cannot close the pool that it opens.

For a client with a `cluster` setting, `libhelm4j` creates the Kubernetes clients itself instead of through Helm's settings, which always mix in environment variables. It keeps the API discovery of such a cluster in memory for one operation.

## Tests

| Recipe              | Scope                                                                   | Needs                                 |
| ------------------- | ----------------------------------------------------------------------- | ------------------------------------- |
| `just go-test`      | Go operations against an API server that only stores releases           | Go                                    |
| `just test`         | The Java API through the native library, without a cluster              | Go                                    |
| `just cluster-test` | The Java API on a kind cluster, checked with `kubectl` and the Helm CLI | A kind cluster, `kubectl`, and `helm` |

`just cluster-test <name>` takes the kubeconfig from kind, so the tests cannot reach any other cluster. The name defaults to `helm4j`, the cluster of `just dev-env`. CI runs all three, and the first two on both platforms.
