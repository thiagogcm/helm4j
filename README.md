# Helm4j

Helm4j is an experimental Java 25 API for Helm v4. It uses typed requests and results instead of invoking the Helm CLI. It runs Helm's Go SDK inside the Java process, through the native library `libhelm4j.so` and Java's Foreign Function & Memory API.

## Current status

- Release, chart, repository, registry, and version operations are implemented end to end.
- Helm is pinned to `helm.sh/helm/v4 v4.3.3`.
- The native library supports [Linux on x86-64 and arm64](docs/architecture.md#native-library).
- Artifacts are not published, so build them from source. The project version is `1.0-SNAPSHOT`.

See [feature parity](docs/feature-parity.md) for supported operations and known gaps.

> [!WARNING]
> This project was developed with the assistance of AI agents and has not undergone thorough testing. Please report any issues you encounter.

## Build

Requirements:

- JDK 25
- Go 1.27 with cgo and a C toolchain
- `just` 1.58 or newer

Build the native library for this machine and the Java modules:

```bash
just build
```

Run the full Go, Java, and coverage checks:

```bash
just check
```

Run the tests that need a cluster against a local [kind](https://kind.sigs.k8s.io/) cluster:

```bash
just cluster-test <cluster-name>
```

Use `just --list` for focused tasks.

## Use the client

Add the API and the native library as dependencies, as `helm4j-samples` does:

```kotlin
implementation(project(":helm4j"))
implementation(project(":helm4j-natives"))
```

A modular application also requires both modules:

```java
module my.application {
  requires dev.nthings.helm4j;
  requires dev.nthings.helm4j.natives;
}
```

Allow the module to call native code with the JVM option `--enable-native-access=dev.nthings.helm4j`, or `--enable-native-access=ALL-UNNAMED` for an application on the class path.

Create one client and share it between threads. It holds no resources, so there is nothing to close:

```java
import java.util.Map;

import dev.nthings.helm4j.HelmClient;
import dev.nthings.helm4j.chart.Chart;

var helm = HelmClient.create();
var release =
    helm.releases("apps")
        .install(
            "web",
            Chart.repository("bitnami/nginx", "21.0.0"),
            o -> o.createNamespace().values(Map.of("replicaCount", 3)));

System.out.println(release.name() + " is " + release.status());
```

`HelmClient.create()` finds the cluster like the Helm CLI. To choose another cluster, credentials, or release storage, set the [client settings](docs/public-api.md#client-settings).

Failures throw a `HelmException` with a [reason](docs/public-api.md#failures) that a program can react to.

## Run the samples

Build the native library, and then run the offline examples:

```bash
just go-build
./gradlew :helm4j-samples:run --args=offline
```

Available sample IDs are `system`, `charts`, `repositories`, and `releases`. With no arguments, the runner executes all four; repository examples need network access and release examples need a Kubernetes cluster.

To run them as a [native image](docs/architecture.md#graalvm-native-image), use GraalVM for JDK 25:

```bash
JAVA_HOME=/path/to/graalvm ./gradlew :helm4j-samples:nativeRun
```

## Documentation

| Document                                 | Purpose                                             |
| ---------------------------------------- | --------------------------------------------------- |
| [Public API](docs/public-api.md)         | Client settings, operations, results, and errors    |
| [Architecture](docs/architecture.md)     | Structure, native calls, native image, and tests    |
| [Feature parity](docs/feature-parity.md) | Implemented Helm operations and current limitations |
