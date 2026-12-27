package dev.nthings.helm4j;

import java.io.IOException;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.function.Consumer;

import com.sun.net.httpserver.HttpServer;
import com.sun.net.httpserver.SimpleFileServer;
import com.sun.net.httpserver.SimpleFileServer.OutputLevel;

import dev.nthings.helm4j.chart.Chart;
import dev.nthings.helm4j.chart.RepositoryChartOptions;

import org.junit.jupiter.api.AfterEach;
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

  private final HelmClient helm = HelmClient.create();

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
      helm.charts().packageChart(chart, o -> o.version(version).destination(repository));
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
  void skipsPreReleasesByDefault() {
    assertResolves(STABLE, options -> {});
  }

  @Test
  void includesPreReleasesOnRequest() {
    assertResolves(PRE_RELEASE, options -> options.includePreReleases());
  }

  @Test
  void prefersThePinnedVersionOverPreReleases() {
    assertResolves(STABLE, options -> options.version(STABLE).includePreReleases());
  }

  private void assertResolves(String version, Consumer<RepositoryChartOptions> options) {
    var charts = helm.charts();
    var url = "http://127.0.0.1:" + server.getAddress().getPort();
    var chart = Chart.repository("demo", options.andThen(o -> o.repositoryUrl(url)));
    var downloads = directory.resolve("downloads");

    var details = charts.inspect(chart);
    var rendered = charts.template("demo", chart);
    var archive = charts.pull(chart, downloads);

    assertEquals(version, details.metadata().version());
    assertTrue(rendered.manifest().contains("version: \"" + version + "\""), rendered::manifest);
    assertEquals(downloads.resolve("demo-" + version + ".tgz"), archive);
    assertTrue(Files.isRegularFile(archive));
  }
}
