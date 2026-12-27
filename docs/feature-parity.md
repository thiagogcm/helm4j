# Feature parity

This page tracks operation-level coverage of the Helm v4.3.3 SDK pinned in `libhelm4j/go.mod`. "Supported" means that the Java client can run the operation. It does not claim parity with every CLI formatting flag.

## Supported operations

| Area            | Helm operations                                                            | Java API         | Status    |
| --------------- | -------------------------------------------------------------------------- | ---------------- | --------- |
| Releases        | install, upgrade, uninstall, rollback, history, list, test                 | `releases()`     | Supported |
| Release data    | status, get all, values, manifest, hooks, notes, metadata                  | `releases()`     | Supported |
| Charts          | search repo, search hub, show chart/values/readme/CRDs/all, template, lint | `charts()`       | Supported |
| Chart artifacts | pull, push, package, dependency list, update, and build                    | `charts()`       | Supported |
| Repositories    | add, update, list, remove                                                  | `repositories()` | Supported |
| Registries      | login, logout                                                              | `registries()`   | Supported |
| Client          | version                                                                    | `version()`      | Supported |

Helm v4 wait strategies (`WATCHER`, `LEGACY`, `HOOK_ONLY`), server-side apply choices, OCI chart references, credentials, and TLS options are available where the underlying action accepts them.

## Gaps

| Capability                                   | Current state                                                           |
| -------------------------------------------- | ----------------------------------------------------------------------- |
| Generated release names                      | Not exposed, because an application can create a name itself            |
| Repository index, chart create, chart verify | Not exposed                                                             |
| Helm plugins                                 | Not exposed                                                             |
| Label selector in every namespace, with SQL  | Finds nothing, because Helm reads labels in one namespace only          |
| Native distribution                          | JARs for Linux on x86-64 and arm64, built from source and not published |

CLI presentation and shell integration commands such as completion, environment output, and generated command docs are intentionally outside the typed SDK surface.
