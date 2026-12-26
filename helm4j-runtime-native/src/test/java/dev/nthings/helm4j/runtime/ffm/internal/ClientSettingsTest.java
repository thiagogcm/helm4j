package dev.nthings.helm4j.runtime.ffm.internal;

import java.io.IOException;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;

import com.sun.net.httpserver.HttpServer;

import dev.nthings.helm4j.HelmClient;
import dev.nthings.helm4j.auth.Credentials;
import dev.nthings.helm4j.auth.TlsOptions;
import dev.nthings.helm4j.chart.ChartRef;
import dev.nthings.helm4j.config.ClusterConnection;
import dev.nthings.helm4j.config.HelmFiles;
import dev.nthings.helm4j.release.DryRunMode;
import dev.nthings.helm4j.repository.RepositorySummary;

import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

/** Runs clients with different settings next to each other, against loopback servers. */
@DisplayName("Client settings (requires libhelm4j.so)")
class ClientSettingsTest {

  @TempDir Path directory;

  private HttpServer server;

  @BeforeAll
  static void requireNativeLibrary() {
    NativeLibraryAssumption.assumeAvailable();
  }

  @BeforeEach
  void startServer() throws IOException {
    server = HttpServer.create(new InetSocketAddress(InetAddress.getLoopbackAddress(), 0), 0);
    server.start();
  }

  @AfterEach
  void stopServer() {
    if (server != null) {
      server.stop(0);
    }
  }

  @Test
  void worksInTheNamespaceOfItsContext() throws IOException {
    Files.writeString(
        directory.resolve("Chart.yaml"),
        """
        apiVersion: v2
        name: demo
        version: 1.0.0
        """);

    try (var helm = HelmClient.create(b -> b.cluster(ClusterConnection.context("team-a")))) {
      var release =
          helm.releases()
              .install(b ->
                  b.releaseName("demo").chart(ChartRef.local(directory)).dryRun(DryRunMode.CLIENT));

      assertEquals("team-a", release.namespace());
    }
  }

  @Test
  void keepsItsOwnRepositories() {
    respond(
        "/index.yaml",
        """
        apiVersion: v1
        entries:
          demo: [{apiVersion: v2, name: demo, version: 1.0.0, urls: [demo-1.0.0.tgz]}]
        """);

    try (var helm = clientIn("first");
        var otherHelm = clientIn("second")) {
      helm.repositories().add(b -> b.name("mine").url("http://" + host()));
      otherHelm.repositories().add(b -> b.name("other").url("http://" + host()));

      assertEquals(List.of("mine"), repositories(helm));
      assertEquals(List.of("other"), repositories(otherHelm));
      assertEquals(
          "mine/demo",
          helm.charts().searchRepository(b -> b.keyword("demo")).first().orElseThrow().name());
    }
  }

  @Test
  void keepsItsOwnRegistryLogins() throws IOException {
    respond("/v2/", "{}");

    try (var helm = clientIn("first")) {
      helm.registries()
          .login(b ->
              b.hostname(host())
                  .credentials(Credentials.basic("robot", "s3cret"))
                  .tls(TlsOptions.builder().plainHttp(true).build()));
    }

    var logins = Files.readString(directory.resolve("first/registry/config.json"));
    assertTrue(logins.contains(host()), logins);
  }

  private HelmClient clientIn(String name) {
    return HelmClient.create(b -> b.files(HelmFiles.in(directory.resolve(name))));
  }

  private static List<String> repositories(HelmClient helm) {
    return helm.repositories().list().stream().map(RepositorySummary::name).toList();
  }

  private String host() {
    return "127.0.0.1:" + server.getAddress().getPort();
  }

  private void respond(String path, String body) {
    server.createContext(
        path,
        exchange -> {
          try (exchange) {
            exchange.sendResponseHeaders(200, body.length());
            exchange.getResponseBody().write(body.getBytes());
          }
        });
  }
}
