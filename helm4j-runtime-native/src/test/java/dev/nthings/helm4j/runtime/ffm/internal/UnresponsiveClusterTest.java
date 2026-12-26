package dev.nthings.helm4j.runtime.ffm.internal;

import java.io.IOException;
import java.net.InetAddress;
import java.net.ServerSocket;
import java.time.Duration;
import java.util.ArrayList;

import dev.nthings.helm4j.HelmClient;
import dev.nthings.helm4j.config.ClusterConnection;
import dev.nthings.helm4j.errors.HelmException;
import dev.nthings.helm4j.errors.HelmException.Reason;

import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

@DisplayName("Clusters that do not answer (requires libhelm4j.so)")
class UnresponsiveClusterTest {

  @BeforeAll
  static void requireNativeLibrary() {
    NativeLibraryAssumption.assumeAvailable();
  }

  @Test
  void waitingOperationsLeaveOtherVirtualThreadsRunning() throws Exception {
    var operations = new ArrayList<Thread>();
    try (var silent = new ServerSocket(0, 0, InetAddress.getLoopbackAddress());
        var helm = connect(silent)) {
      // One more than there are carrier threads, by default.
      for (var i = 0; i <= Runtime.getRuntime().availableProcessors(); i++) {
        operations.add(
            Thread.startVirtualThread(
                () -> assertThrows(HelmException.class, () -> helm.releases().list(b -> {}))));
      }
      try (var _ = silent.accept()) {
        assertTrue(Thread.startVirtualThread(() -> {}).join(Duration.ofSeconds(5)));
      }
    }
    for (var operation : operations) {
      operation.join();
    }
  }

  @Test
  void reportsAnUnreachableCluster() throws IOException {
    var closed = new ServerSocket(0, 0, InetAddress.getLoopbackAddress());
    closed.close();

    try (var helm = connect(closed)) {
      var error = assertThrows(HelmException.class, () -> helm.releases().list(b -> {}));

      assertEquals(Reason.CLUSTER_UNREACHABLE, error.reason());
    }
  }

  private static HelmClient connect(ServerSocket server) {
    var url = "https://127.0.0.1:" + server.getLocalPort();
    return HelmClient.create(b -> b.cluster(ClusterConnection.apiServer(url, "token", null)));
  }
}
