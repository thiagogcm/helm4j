package dev.nthings.helm4j.cluster;

import java.nio.file.Path;
import java.util.List;
import java.util.Map;
import java.util.Optional;

import dev.nthings.helm4j.ClusterConnection;
import dev.nthings.helm4j.HelmClient;
import dev.nthings.helm4j.chart.Values;
import dev.nthings.helm4j.release.HookEvent;
import dev.nthings.helm4j.release.ReleaseStatus;
import dev.nthings.helm4j.release.Releases;
import dev.nthings.helm4j.release.TestRun;
import dev.nthings.helm4j.release.ValuesPolicy;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.RegisterExtension;
import org.junit.jupiter.api.io.TempDir;

import static org.junit.jupiter.api.Assertions.assertEquals;

@DisplayName("Releases")
class ReleaseTest {

  @RegisterExtension final TestNamespace namespace = new TestNamespace();

  @TempDir Path directory;

  private Releases releases;
  private TestChart chart;

  @BeforeEach
  void connect() {
    var connection = ClusterConnection.kubeconfigContent(namespace.kubeconfig());
    releases = HelmClient.create(o -> o.cluster(connection)).releases(namespace.name());
    chart = TestChart.create(directory);
  }

  @Test
  void upgradeKeepsOrDropsValuesOfTheCurrentRevision() {
    chart.with("values.yaml", "{message: default, kept: default}");
    releases.install(
        "demo", chart.reference(), o -> o.values(Values.yaml("{message: one, kept: one}")));

    var reused =
        releases.upgrade(
            "demo",
            chart.reference(),
            o -> o.values(Map.of("message", "two")).valuesPolicy(ValuesPolicy.REUSE));
    var reset =
        releases.upgrade("demo", chart.reference(), o -> o.values(Map.of("message", "three")));

    assertEquals(Map.of("message", "two", "kept", "one"), reused.values());
    assertEquals(Map.of("message", "three"), reset.values());
    assertEquals(Map.of("message", "three", "kept", "default"), releases.computedValues("demo"));
    assertEquals(reset, releases.get("demo"));
    assertEquals(reused.values(), releases.get("demo", o -> o.revision(2)).values());
  }

  @Test
  void hasOnlyTheLabelsOfTheUser() {
    releases.install("demo", chart.reference(), o -> o.labels(Map.of("team", "web")));

    assertEquals(Map.of("team", "web"), releases.get("demo").labels());
    assertEquals(1, releases.list(o -> o.selector("team=web")).size());
    assertEquals(List.of(), releases.list(o -> o.selector("team!=web")));
  }

  @Test
  void rollbackRestoresAnEarlierRevision() {
    releases.install("demo", chart.reference(), o -> o.values(Map.of("message", "one")));
    releases.upgrade("demo", chart.reference(), o -> o.values(Map.of("message", "two")));

    var restored = releases.rollback("demo", o -> o.revision(1));

    assertEquals(3, restored.revision());
    assertEquals(ReleaseStatus.DEPLOYED, restored.status());
    assertEquals(Map.of("message", "one"), restored.values());
  }

  @Test
  void uninstallReportsWhetherThereWasARelease() {
    releases.install("demo", chart.reference());

    var uninstalled = releases.uninstall("demo").orElseThrow();

    assertEquals("demo", uninstalled.name());
    assertEquals(ReleaseStatus.UNINSTALLED, uninstalled.status());
    assertEquals(Optional.empty(), releases.uninstall("demo", o -> o.ignoreNotFound()));
    assertEquals(List.of(), releases.list());
  }

  @Test
  void testReportsTheTestsThatRan() {
    chart
        .with("templates/tests/first.yaml", testPod("first", 1, "true"))
        .with("templates/tests/second.yaml", testPod("second", 2, "false"))
        .with("templates/tests/third.yaml", testPod("third", 3, "true"));
    var release = releases.install("demo", chart.reference());

    var runs = releases.test("demo");
    var passing = releases.test("demo", o -> o.only("third"));

    assertEquals(List.of(HookEvent.TEST), release.hooks().getFirst().events());
    assertEquals(List.of("first", "second"), runs.stream().map(TestRun::name).toList());
    assertEquals(
        List.of(TestRun.Status.SUCCEEDED, TestRun.Status.FAILED),
        runs.stream().map(TestRun::status).toList());
    assertEquals(List.of("third"), passing.stream().map(TestRun::name).toList());
  }

  private static String testPod(String name, int order, String command) {
    return """
    apiVersion: v1
    kind: Pod
    metadata:
      name: %s
      annotations:
        helm.sh/hook: test
        helm.sh/hook-weight: "%d"
    spec:
      restartPolicy: Never
      containers: [{name: test, image: "busybox:1.37", command: ["%s"]}]
    """
        .formatted(name, order, command);
  }
}
