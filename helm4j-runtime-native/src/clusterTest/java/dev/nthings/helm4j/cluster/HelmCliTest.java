package dev.nthings.helm4j.cluster;

import java.nio.file.Path;
import java.time.Duration;
import java.util.List;
import java.util.Map;

import dev.nthings.helm4j.HelmClient;
import dev.nthings.helm4j.config.ClusterConnection;
import dev.nthings.helm4j.errors.HelmCommandException;
import dev.nthings.helm4j.release.HistoryEntry;

import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.RegisterExtension;
import org.junit.jupiter.api.io.TempDir;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

/** Checks the releases of Helm4J with the Helm CLI, and the other way around. */
@DisplayName("Releases shared with the Helm CLI")
class HelmCliTest {

  @RegisterExtension final TestNamespace namespace = new TestNamespace();

  @TempDir Path directory;

  private HelmClient helm;
  private TestChart chart;

  @BeforeEach
  void connect() {
    var connection = ClusterConnection.kubeconfigContent(namespace.kubeconfig());
    helm = HelmClient.create(b -> b.cluster(connection));
    chart = TestChart.create(directory);
  }

  @AfterEach
  void close() {
    helm.close();
  }

  @Test
  void bothChangeTheSameRelease() {
    helm.releases()
        .install(b ->
            b.releaseName("demo").chart(chart.reference()).values(Map.of("message", "library")));
    namespace.helm("upgrade", "demo", directory.toString(), "--set", "message=cli");
    helm.releases()
        .upgrade(b ->
            b.releaseName("demo")
                .chart(chart.reference())
                .values(Map.of("message", "library again")));
    namespace.helm("rollback", "demo", "2");

    assertEquals(
        List.of(1, 2, 3, 4),
        helm.releases().history(b -> b.releaseName("demo")).stream()
            .map(HistoryEntry::revision)
            .toList());
    assertEquals(
        "cli", namespace.kubectl("get", "configmap", "demo", "-o", "jsonpath={.data.message}"));
  }

  @Test
  void upgradeRemovesAFailedInstall() {
    chart.with(
        "templates/pod.yaml",
        """
        apiVersion: v1
        kind: Pod
        metadata:
          name: demo
        spec:
          nodeSelector: {helm4j: no-such-node}
          containers: [{name: demo, image: none}]
        """);

    assertThrows(
        HelmCommandException.class,
        () ->
            helm.releases()
                .upgrade(b ->
                    b.releaseName("demo")
                        .chart(chart.reference())
                        .install(true)
                        .rollbackOnFailure(true)
                        .timeout(Duration.ofSeconds(3))));

    assertEquals("", namespace.helm("list", "--short"));
    assertEquals(
        "", namespace.kubectl("get", "configmap", "demo", "--ignore-not-found", "-o", "name"));
  }
}
