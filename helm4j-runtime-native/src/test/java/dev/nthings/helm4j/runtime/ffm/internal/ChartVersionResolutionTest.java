package dev.nthings.helm4j.runtime.ffm.internal;

import java.io.IOException;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.nio.file.Files;
import java.nio.file.Path;

import com.sun.net.httpserver.HttpServer;
import com.sun.net.httpserver.SimpleFileServer;
import com.sun.net.httpserver.SimpleFileServer.OutputLevel;

import dev.nthings.helm4j.chart.ChartRef;
import dev.nthings.helm4j.chart.ChartSource;
import dev.nthings.helm4j.chart.PackageChartRequest;
import dev.nthings.helm4j.chart.PullRequest;
import dev.nthings.helm4j.chart.ShowMode;
import dev.nthings.helm4j.chart.ShowRequest;
import dev.nthings.helm4j.chart.TemplateRequest;
import dev.nthings.helm4j.runtime.ffm.FfmHelmEngineProvider;
import dev.nthings.helm4j.spi.HelmEngine;
import dev.nthings.helm4j.spi.HelmEngineConfig;

import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.AutoClose;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

/**
 * Resolves chart versions through the real libhelm4j library, against a loopback repository whose
 * newest version is a pre-release.
 */
@DisplayName("Chart version resolution (requires libhelm4j.so)")
class ChartVersionResolutionTest {

  private static final String STABLE = "1.0.0";
  private static final String PRE_RELEASE = "1.1.0-rc.1";

  @TempDir Path directory;

  @AutoClose
  private final HelmEngine engine = new FfmHelmEngineProvider().create(HelmEngineConfig.empty());

  private HttpServer server;

  @BeforeAll
  static void requireNativeLibrary() {
    NativeLibraryAssumption.assumeAvailable();
  }

  @BeforeEach
  void serveRepository() throws IOException {
    var chart = directory.resolve("demo");
    Files.createDirectories(chart.resolve("templates"));
    Files.writeString(
        chart.resolve("Chart.yaml"),
        """
        apiVersion: v2
        name: demo
        version: 0.0.0
        """);
    Files.writeString(
        chart.resolve("templates/configmap.yaml"),
        """
        apiVersion: v1
        kind: ConfigMap
        metadata:
          name: demo
        data:
          version: "{{ .Chart.Version }}"
        """);

    var repository = Files.createDirectory(directory.resolve("repository"));
    for (var version : new String[] {STABLE, PRE_RELEASE}) {
      engine
          .charts()
          .packageChart(
              PackageChartRequest.builder()
                  .chartPath(chart)
                  .version(version)
                  .destination(repository)
                  .build());
    }
    Files.writeString(
        repository.resolve("index.yaml"),
        """
        apiVersion: v1
        entries:
          demo:
            - apiVersion: v2
              name: demo
              version: %1$s
              urls: [demo-%1$s.tgz]
            - apiVersion: v2
              name: demo
              version: %2$s
              urls: [demo-%2$s.tgz]
        """
            .formatted(PRE_RELEASE, STABLE));

    server =
        SimpleFileServer.createFileServer(
            new InetSocketAddress(InetAddress.getLoopbackAddress(), 0),
            repository,
            OutputLevel.NONE);
    server.start();
  }

  @AfterEach
  void stopServer() {
    if (server != null) {
      server.stop(0);
    }
  }

  @Test
  void skipsPreReleasesByDefault() throws IOException {
    assertResolves(STABLE, ChartRef.repo("demo"), false);
  }

  @Test
  void includesPreReleasesOnRequest() throws IOException {
    assertResolves(PRE_RELEASE, ChartRef.repo("demo"), true);
  }

  @Test
  void prefersThePinnedVersionOverPreReleases() throws IOException {
    assertResolves(STABLE, ChartRef.repo("demo", STABLE), true);
  }

  private void assertResolves(String version, ChartRef chart, boolean includePreReleaseVersions)
      throws IOException {
    var charts = engine.charts();
    var source =
        ChartSource.builder()
            .repositoryUrl("http://127.0.0.1:" + server.getAddress().getPort())
            .includePreReleaseVersions(includePreReleaseVersions)
            .build();
    var downloads = Files.createDirectory(directory.resolve("downloads"));

    var shown = charts.show(ShowMode.CHART, chart, ShowRequest.builder().source(source).build());
    var rendered =
        charts.template(
            TemplateRequest.builder().releaseName("demo").chart(chart).source(source).build());
    charts.pull(
        PullRequest.builder().chart(chart).source(source).destinationDirectory(downloads).build());

    assertTrue(shown.metadataYaml().contains("version: " + version), shown::metadataYaml);
    assertTrue(rendered.manifest().contains("version: \"" + version + "\""), rendered::manifest);
    try (var files = Files.list(downloads)) {
      assertEquals(
          "demo-" + version + ".tgz", files.findFirst().orElseThrow().getFileName().toString());
    }
  }
}
