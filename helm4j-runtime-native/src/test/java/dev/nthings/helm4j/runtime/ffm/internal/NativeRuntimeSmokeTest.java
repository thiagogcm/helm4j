package dev.nthings.helm4j.runtime.ffm.internal;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Map;

import dev.nthings.helm4j.chart.ChartRef;
import dev.nthings.helm4j.chart.DependencyRequest;
import dev.nthings.helm4j.chart.LintRequest;
import dev.nthings.helm4j.chart.PackageChartRequest;
import dev.nthings.helm4j.chart.ShowMode;
import dev.nthings.helm4j.chart.ShowRequest;
import dev.nthings.helm4j.chart.TemplateRequest;
import dev.nthings.helm4j.release.DryRunMode;
import dev.nthings.helm4j.release.InstallRelease;
import dev.nthings.helm4j.release.Release;
import dev.nthings.helm4j.runtime.ffm.FfmHelmEngineProvider;
import dev.nthings.helm4j.spi.HelmEngine;
import dev.nthings.helm4j.spi.HelmEngineConfig;

import org.junit.jupiter.api.AutoClose;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * Smoke test that loads the real libhelm4j library and exercises the FFM bridge end to end with
 * operations that need neither network nor cluster.
 */
@DisplayName("Native runtime smoke test (requires libhelm4j.so)")
class NativeRuntimeSmokeTest {

  @TempDir Path directory;

  @AutoClose
  private final HelmEngine engine = new FfmHelmEngineProvider().create(HelmEngineConfig.empty());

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
    var version = engine.system().version();

    assertNotNull(version.version());
    assertNotNull(version.helmVersion());
  }

  @Test
  void showsChartMetadataWithHelmFieldNames() {
    var result =
        engine.charts().show(ShowMode.ALL, ChartRef.local(chart), ShowRequest.builder().build());

    assertTrue(result.metadataYaml().contains("appVersion: 4.5.6"), result::metadataYaml);
    assertEquals("size: 1", result.valuesYaml().strip());
  }

  @Test
  void rendersLargeIntegersWithoutScientificNotation() {
    var request =
        TemplateRequest.builder()
            .releaseName("demo")
            .chart(ChartRef.local(chart))
            .values(Map.of("size", 9_007_199_254_740_993L))
            .build();

    var manifest = engine.charts().template(request).manifest();

    assertTrue(manifest.contains("size: \"9007199254740993\""), manifest);
  }

  @Test
  void resolvesTheNamespaceWhenTheRequestHasNone() {
    var rendered =
        engine
            .charts()
            .template(
                TemplateRequest.builder().releaseName("demo").chart(ChartRef.local(chart)).build());

    assertTrue(rendered.manifest().contains("namespace: default"), rendered::manifest);
    assertEquals("default", dryRunInstall(engine).namespace());
  }

  @Test
  void usesTheKubeContextOfTheEngine() {
    var config = new HelmEngineConfig("team-a", Map.of());

    try (var teamEngine = new FfmHelmEngineProvider().create(config)) {
      assertEquals("team-a", dryRunInstall(teamEngine).namespace());
    }
  }

  @Test
  void lintsPackagesAndListsDependencies() {
    var charts = engine.charts();

    var lint = charts.lint(LintRequest.builder().chartPath(chart).build());
    var archive =
        charts.packageChart(
            PackageChartRequest.builder().chartPath(chart).destination(directory).build());
    var dependencies = charts.dependency(DependencyRequest.builder().chartPath(chart).build());

    assertEquals(0, lint.chartsFailed());
    assertEquals(directory.resolve("demo-1.2.3.tgz").toString(), archive.path());
    assertTrue(dependencies.output().contains("no dependencies"), dependencies::output);
  }

  private Release dryRunInstall(HelmEngine engine) {
    return engine
        .releases()
        .install(
            InstallRelease.builder()
                .releaseName("demo")
                .chart(ChartRef.local(chart))
                .dryRun(DryRunMode.CLIENT)
                .build());
  }
}
