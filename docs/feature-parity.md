# Feature parity

This page tracks operation-level coverage of the Helm v4.3.3 SDK pinned in `libhelm4j/go.mod`. "Supported" means that the Java client can run the operation. It does not claim parity with every CLI formatting flag.

## Supported operations

| Area            | Helm operations                                                            | Java API         | Status    |
| --------------- | -------------------------------------------------------------------------- | ---------------- | --------- |
| Releases        | install, upgrade, uninstall, rollback, history, list, test                 | `releases()`     | Supported |
| Release data    | status, get all, values, manifest, hooks, notes, metadata                  | `releases()`     | Supported |
| Charts          | search repo, search hub, show chart/values/readme/CRDs/all, template, lint | `charts()`       | Supported |
| Chart artifacts | pull, push, package, dependency list                                       | `charts()`       | Supported |
| Repositories    | add, update, list, remove                                                  | `repositories()` | Supported |
| Registries      | login, logout                                                              | `registries()`   | Supported |
| Client          | version                                                                    | `version()`      | Supported |

Helm v4 wait strategies (`WATCHER`, `LEGACY`, `HOOK_ONLY`), server-side apply choices, OCI chart references, credentials, and TLS options are available where the underlying action accepts them.

## Gaps

| Capability                                   | Current state                                                                      |
| -------------------------------------------- | ---------------------------------------------------------------------------------- |
| Dependency build and update                  | Implemented inside `libhelm4j`, but `DependencyRequest` exposes only list behavior |
| Generated release names                      | Not exposed, because an application can create a name itself                       |
| Repository index, chart create, chart verify | Not exposed                                                                        |
| Helm plugins                                 | Not exposed                                                                        |
| Native distribution                          | Linux `libhelm4j.so` is built from source; no published platform artifacts         |

CLI presentation and shell integration commands such as completion, environment output, and generated command docs are intentionally outside the typed SDK surface.
