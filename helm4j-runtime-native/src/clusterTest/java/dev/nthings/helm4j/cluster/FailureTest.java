package dev.nthings.helm4j.cluster;

import java.nio.file.Path;
import java.time.Duration;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.Future;
import java.util.concurrent.TimeUnit;
import java.util.function.Consumer;

import dev.nthings.helm4j.HelmClient;
import dev.nthings.helm4j.config.ClusterConnection;
import dev.nthings.helm4j.errors.HelmException;
import dev.nthings.helm4j.errors.HelmException.Reason;
import dev.nthings.helm4j.release.InstallRelease;
import dev.nthings.helm4j.release.Release;
import dev.nthings.helm4j.release.ReleaseStatus;

import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.RegisterExtension;
import org.junit.jupiter.api.io.TempDir;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

@DisplayName("Failed and interrupted operations")
class FailureTest {

  /** No node can run this pod, so a release with it never becomes ready. */
  private static final String PENDING_POD =
      """
      apiVersion: v1
      kind: Pod
      metadata:
        name: demo
      spec:
        nodeSelector: {helm4j: no-such-node}
        containers: [{name: demo, image: none}]
      """;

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
  void reportsAMissingRelease() {
    var error =
        assertThrows(HelmException.class, () -> helm.releases().status(b -> b.releaseName("demo")));

    assertEquals(Reason.RELEASE_NOT_FOUND, error.reason());
  }

  @Test
  void reportsANameInUse() {
    install(b -> {});

    var error = assertThrows(HelmException.class, () -> install(b -> {}));

    assertEquals(Reason.RELEASE_EXISTS, error.reason());
  }

  @Test
  void reportsATimeoutWithTheFailedRelease() {
    chart.with("templates/pod.yaml", PENDING_POD);

    var error =
        assertThrows(HelmException.class, () -> install(b -> b.timeout(Duration.ofSeconds(1))));

    assertEquals(Reason.TIMEOUT, error.reason());
    assertEquals(ReleaseStatus.FAILED, error.release().orElseThrow().status());
  }

  @Test
  void interruptEndsAnInstallAndMarksItFailed() throws Exception {
    chart.with("templates/pod.yaml", PENDING_POD);

    var install = start(() -> install(b -> {}));
    var conflict =
        assertThrows(
            HelmException.class,
            () -> helm.releases().upgrade(b -> b.releaseName("demo").chart(chart.reference())));
    var error = install.interrupt();

    assertEquals(Reason.OPERATION_IN_PROGRESS, conflict.reason());
    assertEquals(Reason.CANCELLED, error.reason());
    assertEquals("demo", namespace.helm("list", "--failed", "--short"));
  }

  @Test
  void interruptedUpgradeStillRollsBack() throws Exception {
    install(b -> {});
    chart.with("templates/pod.yaml", PENDING_POD);

    var upgrade =
        start(() ->
            helm.releases()
                .upgrade(
                    b -> b.releaseName("demo").chart(chart.reference()).rollbackOnFailure(true)));
    var error = upgrade.interrupt();

    assertEquals(Reason.CANCELLED, error.reason());
    assertEquals("demo", namespace.helm("list", "--deployed", "--short"));
    assertEquals("", namespace.kubectl("get", "pod", "--output", "name"));
  }

  private Release install(Consumer<InstallRelease.Builder> options) {
    return helm.releases()
        .install(b -> {
          b.releaseName("demo").chart(chart.reference());
          options.accept(b);
        });
  }

  /** Starts an operation in a virtual thread and returns once it waits for the pod. */
  private RunningOperation start(Runnable operation) throws InterruptedException {
    var outcome = new CompletableFuture<Throwable>();
    var thread =
        Thread.startVirtualThread(() -> {
          try {
            operation.run();
            outcome.complete(new AssertionError("The operation did not fail"));
          } catch (HelmException error) {
            // An interrupted thread must stay so for the code that called it.
            outcome.complete(Thread.interrupted() ? error : new AssertionError("no interrupt"));
          }
        });
    while (namespace.kubectl("get", "pod", "demo", "--ignore-not-found", "-o", "name").isEmpty()) {
      Thread.sleep(100);
    }
    return new RunningOperation(thread, outcome);
  }

  private record RunningOperation(Thread thread, Future<Throwable> outcome) {

    /** Interrupts the operation long before its timeout of five minutes. */
    HelmException interrupt() throws Exception {
      thread.interrupt();
      return (HelmException) outcome.get(30, TimeUnit.SECONDS);
    }
  }
}
