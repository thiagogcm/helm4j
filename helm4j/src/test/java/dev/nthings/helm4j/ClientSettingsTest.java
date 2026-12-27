package dev.nthings.helm4j;

import java.io.IOException;
import java.net.InetAddress;
import java.net.InetSocketAddress;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.temporal.ChronoUnit;
import java.util.List;
import java.util.Map;
import java.util.stream.Collectors;

import com.sun.net.httpserver.HttpServer;

import dev.nthings.helm4j.HelmException.Reason;
import dev.nthings.helm4j.chart.Chart;
import dev.nthings.helm4j.release.DryRunMode;
import dev.nthings.helm4j.repository.Repository;
import dev.nthings.helm4j.repository.RepositoryUpdate;

import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

/** Runs clients with different settings next to each other, against loopback servers. */
@DisplayName("Client settings")
class ClientSettingsTest {

  private static final Credentials CREDENTIALS = new Credentials("robot", "s3cret");

  @TempDir Path directory;

  private HttpServer server;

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

    var helm = HelmClient.create(b -> b.cluster(ClusterConnection.context("team-a")));
    var release =
        helm.releases().install("demo", Chart.local(directory), o -> o.dryRun(DryRunMode.CLIENT));

    assertEquals("team-a", release.namespace());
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

    var helm = clientIn("first");
    var otherHelm = clientIn("second");
    helm.repositories().add("mine", url());
    otherHelm.repositories().add("other", url());

    assertEquals(List.of(new Repository("mine", url())), helm.repositories().list());
    assertEquals(List.of(new Repository("other", url())), otherHelm.repositories().list());
    assertEquals("mine/demo", helm.charts().searchRepositories("demo").getFirst().name());
  }

  @Test
  void keepsItsOwnRegistryLogins() throws IOException {
    respond("/v2/", "{}");

    var helm = clientIn("first");
    helm.registries().login(host(), CREDENTIALS, TlsOptions::plainHttp);

    var logins = directory.resolve("first/registry/config.json");
    assertTrue(Files.readString(logins).contains(host()));

    helm.registries().logout(host());

    assertFalse(Files.readString(logins).contains(host()));
  }

  @Test
  void reportsRejectedCredentials() {
    respond("/", 401, "");
    var helm = clientIn("first");

    var repository =
        assertThrows(
            HelmException.class,
            () -> helm.repositories().add("mine", url(), o -> o.credentials(CREDENTIALS)));
    var registry =
        assertThrows(
            HelmException.class,
            () -> helm.registries().login(host(), CREDENTIALS, TlsOptions::plainHttp));
    var anonymous =
        assertThrows(
            HelmException.class,
            () ->
                helm.charts()
                    .inspect(
                        Chart.oci(
                            "oci://" + host() + "/demo:1.0.0", o -> o.tls(TlsOptions::plainHttp))));

    assertEquals(Reason.ACCESS_DENIED, repository.reason());
    assertEquals(Reason.ACCESS_DENIED, registry.reason());
    assertEquals(Reason.ACCESS_DENIED, anonymous.reason());
    assertEquals(List.of(), helm.repositories().list());
  }

  @Test
  void acceptsATimeoutWithoutAnEnd() {
    respond("/index.yaml", "{apiVersion: v1, entries: {}}");
    var repositories = clientIn("first").repositories();

    repositories.add("mine", url(), o -> o.timeout(ChronoUnit.FOREVER.getDuration()));

    assertEquals(List.of(new Repository("mine", url())), repositories.list());
  }

  @Test
  void reportsTheOutcomeOfAnUpdateForEachRepository() {
    respond("/good/index.yaml", "{apiVersion: v1, entries: {}}");
    respond("/gone/index.yaml", "{apiVersion: v1, entries: {}}");
    var repositories = clientIn("first").repositories();
    repositories.add("good", url() + "/good");
    repositories.add("gone", url() + "/gone");
    server.removeContext("/gone/index.yaml");

    var updates = repositories.update();

    var outcomes =
        updates.stream()
            .collect(Collectors.toMap(RepositoryUpdate::name, RepositoryUpdate::succeeded));
    assertEquals(Map.of("good", true, "gone", false), outcomes);
  }

  private HelmClient clientIn(String name) {
    return HelmClient.create(b -> b.files(HelmFiles.in(directory.resolve(name))));
  }

  private String host() {
    return "127.0.0.1:" + server.getAddress().getPort();
  }

  private String url() {
    return "http://" + host();
  }

  private void respond(String path, String body) {
    respond(path, 200, body);
  }

  private void respond(String path, int status, String body) {
    server.createContext(
        path,
        exchange -> {
          try (exchange) {
            if (status == 401) {
              exchange.getResponseHeaders().add("WWW-Authenticate", "Basic realm=\"test\"");
            }
            exchange.sendResponseHeaders(status, body.length());
            exchange.getResponseBody().write(body.getBytes());
          }
        });
  }
}
