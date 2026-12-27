package dev.nthings.helm4j;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.Map;

import dev.nthings.helm4j.chart.Chart;
import dev.nthings.helm4j.chart.ChartDependency;
import dev.nthings.helm4j.chart.ChartMetadata;
import dev.nthings.helm4j.chart.LintMessage;
import dev.nthings.helm4j.release.DryRunMode;

import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * Smoke test that loads the real libhelm4j library and exercises the FFM bridge end to end with
 * operations that need neither network nor cluster.
 */
@DisplayName("Native runtime smoke test (requires libhelm4j.so)")
class NativeRuntimeSmokeTest {

  @TempDir Path directory;

  private final HelmClient helm = HelmClient.create();

  private Path chart;

  @BeforeAll
  static void requireNativeLibrary() {
    NativeLibraryAssumption.assumeAvailable();
  }

  @BeforeEach
  void writeChart() throws IOException {
    chart = directory.resolve("demo");
    Files.createDirectories(chart.resolve("templates"));
    Files.writeString(
        chart.resolve("Chart.yaml"),
        """
        apiVersion: v2
        name: demo
        version: 1.2.3
        appVersion: "4.5.6"
        """);
    Files.writeString(chart.resolve("values.yaml"), "size: 1\n");
    Files.writeString(
        chart.resolve("templates/configmap.yaml"),
        """
        apiVersion: v1
        kind: ConfigMap
        metadata:
          name: demo
          namespace: {{ .Release.Namespace }}
        data:
          size: "{{ .Values.size }}"
        """);
  }

  @Test
  void reportsVersion() {
    var version = helm.version();

    assertNotNull(version.version());
    assertNotNull(version.helmVersion());
  }

  @Test
  void inspectsAChart() throws IOException {
    Files.writeString(
        chart.resolve("Chart.yaml"),
        """
        apiVersion: v2
        name: demo
        version: 1.2.3
        appVersion: "4.5.6"
        type: library
        maintainers: [{name: Ada, email: ada@example.com}]
        dependencies:
          - {name: cache, version: ^1.0.0, repository: "https://example.com", alias: store}
        """);

    var details = helm.charts().inspect(Chart.local(chart));

    var metadata = details.metadata();
    assertEquals("4.5.6", metadata.appVersion());
    assertEquals(ChartMetadata.Type.LIBRARY, metadata.type());
    assertEquals(
        List.of(new ChartMetadata.Maintainer("Ada", "ada@example.com", "")),
        metadata.maintainers());
    assertEquals("size: 1", details.values().strip());
    var dependency = details.dependencies().getFirst();
    assertEquals("store", dependency.alias());
    assertEquals(ChartDependency.Status.MISSING, dependency.status());
  }

  @Test
  void rendersLargeIntegersWithoutScientificNotation() {
    var values = Map.of("size", 9_007_199_254_740_993L);

    var manifest =
        helm.charts().template("demo", Chart.local(chart), o -> o.values(values)).manifest();

    assertTrue(manifest.contains("size: \"9007199254740993\""), manifest);
  }

  @Test
  void resolvesTheNamespaceWhenTheRequestHasNone() {
    var rendered = helm.charts().template("demo", Chart.local(chart));

    var installed =
        helm.releases().install("demo", Chart.local(chart), o -> o.dryRun(DryRunMode.CLIENT));

    assertTrue(rendered.manifest().contains("namespace: default"), rendered::manifest);
    assertEquals("default", installed.namespace());
  }

  @Test
  void reportsMistakesInAChart() throws IOException {
    Files.writeString(chart.resolve("templates/configmap.yaml"), "{{ .Values.missing.key }}");

    var report = helm.charts().lint(chart);

    assertFalse(report.passed());
    var error =
        report.messages().stream()
            .filter(message -> message.severity() == LintMessage.Severity.ERROR)
            .findFirst()
            .orElseThrow();
    assertTrue(error.message().contains("nil pointer"), error::message);
  }

  @Test
  void packagesAChart() {
    var archive = helm.charts().packageChart(chart, o -> o.destination(directory));

    assertEquals(directory.resolve("demo-1.2.3.tgz"), archive);
    assertEquals("1.2.3", helm.charts().inspect(Chart.local(archive)).metadata().version());
  }
}
