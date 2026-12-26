# helm4j dev workflow. Run `just` to list recipes.
#
# Requires: just >= 1.58, JDK 25, Go 1.27 (see libhelm4j/go.mod).
#   - cluster-test additionally needs kind, kubectl, and helm on PATH.
#   - dev recipes (dev-env, typecheck) need Bun >= 1.4.2.

# ── Configuration (single source of truth) ────────────────────────────────────
gradle := "./gradlew --no-daemon" # flip --no-daemon here to affect every gradle recipe
go := "go"
lib_dir := "libhelm4j"
lib_so := lib_dir / "libhelm4j.so"
lib_header := lib_dir / "libhelm4j.h"
native_module := "helm4j-runtime-native"

# List available recipes (grouped).
help:
    @just --list

# ── Build ─────────────────────────────────────────────────────────────────────

# Build everything (Go shared library + Java).
[group('build')]
build: go-build
    {{ gradle }} build

# Remove all build artifacts (Gradle outputs, native library, heap dumps).
[group('build')]
clean:
    {{ gradle }} clean
    rm -f {{ lib_so }} {{ lib_header }} *.hprof

# ── Test & coverage ───────────────────────────────────────────────────────────

# Run Java tests.
[group('test')]
test:
    {{ gradle }} test

# Run the Java tests that need a cluster, against a local kind cluster.
[group('test')]
cluster-test cluster="helm4j": go-build
    #!/usr/bin/env bash
    set -euo pipefail
    # The kubeconfig of kind, so that the tests cannot reach any other cluster.
    HELM4J_TEST_KUBECONFIG="$(mktemp)"
    export HELM4J_TEST_KUBECONFIG
    trap 'rm -f "$HELM4J_TEST_KUBECONFIG"' EXIT
    kind get kubeconfig --name {{ cluster }} > "$HELM4J_TEST_KUBECONFIG"
    {{ gradle }} :{{ native_module }}:clusterTest

# Run Java tests + JaCoCo coverage report + threshold verification.
[group('test')]
coverage:
    {{ gradle }} test jacocoTestReport jacocoTestCoverageVerification
    @echo "Coverage reports: helm4j-*/build/reports/jacoco/test/html/index.html"

# Full verification: Go pipeline, Java build, coverage.
[group('test')]
check: go-all build coverage
    @echo "✓ All checks passed"

# Alias used by CI so dev and CI share one entry point.
alias ci := check

# ── Go ────────────────────────────────────────────────────────────────────────

# Build the Go c-shared library (libhelm4j.so).
[group('go')]
[working-directory('libhelm4j')]
go-build:
    CGO_ENABLED=1 {{ go }} build -buildmode=c-shared -trimpath -ldflags="-s -w -extldflags=-Wl,--version-script=$PWD/libhelm4j.map" -o libhelm4j.so .

# Run Go unit tests.
[group('go')]
[working-directory('libhelm4j')]
go-test:
    {{ go }} test -v -count=1 ./internal/...

# Run go vet.
[group('go')]
[working-directory('libhelm4j')]
go-vet:
    {{ go }} vet ./...

# Apply Go modernisers (go fix, Go 1.27+).
[group('go')]
[working-directory('libhelm4j')]
go-fix:
    {{ go }} fix ./...

# Format Go sources.
[group('go')]
[working-directory('libhelm4j')]
go-fmt:
    gofmt -w .

# go vet + go test + go build.
[group('go')]
go-all: go-vet go-test go-build
    @echo "✓ Go pipeline passed"

# ── Dev ───────────────────────────────────────────────────────────────────────

# Format Go, Java, and this Justfile.
[group('dev')]
fmt: go-fmt
    {{ gradle }} spotlessApply
    just --fmt
    @echo "✓ Formatted Go, Java, and Justfile"

# Spin up the local Kind dev cluster (WSL2-aware).
[group('dev')]
dev-env:
    bun run scripts/dev-env.ts

# Type-check the Bun/TypeScript scripts.
[group('dev')]
typecheck:
    bun run typecheck

# Report the resolved path of each required tool (fails if one is missing).
[group('dev')]
tools:
    @echo "go:   {{ require('go') }}"
    @echo "java: {{ require('java') }}"
    @echo "bun:  {{ require('bun') }}"
