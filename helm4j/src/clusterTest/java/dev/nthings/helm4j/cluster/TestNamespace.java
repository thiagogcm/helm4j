package dev.nthings.helm4j.cluster;

import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.Base64;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.UUID;

import org.junit.jupiter.api.extension.AfterEachCallback;
import org.junit.jupiter.api.extension.BeforeEachCallback;
import org.junit.jupiter.api.extension.ExtensionContext;

import static java.nio.charset.StandardCharsets.UTF_8;

/**
 * A new namespace for each test, with the command line tools that check the cluster independently
 * of Helm4J.
 */
final class TestNamespace implements BeforeEachCallback, AfterEachCallback {

  /**
   * The environment variable with the kubeconfig of the test cluster. {@code KUBECONFIG} is not
   * enough, because the tests would then change whatever cluster a developer works with.
   */
  private static final String KUBECONFIG_VARIABLE = "HELM4J_TEST_KUBECONFIG";

  private String name = "";

  @Override
  public void beforeEach(ExtensionContext context) {
    name = "helm4j-" + UUID.randomUUID();
    kubectl("create", "namespace", name);
  }

  @Override
  public void afterEach(ExtensionContext context) {
    kubectl("delete", "namespace", name, "--wait=false");
  }

  String name() {
    return name;
  }

  String server() {
    return clusterSetting("server");
  }

  String certificateAuthority() {
    return new String(
        Base64.getDecoder().decode(clusterSetting("certificate-authority-data")), UTF_8);
  }

  /** The kubeconfig of the cluster administrator, with this namespace as the current one. */
  String kubeconfig() {
    try {
      var copy = Files.createTempFile("kubeconfig", null);
      try {
        Files.writeString(copy, Files.readString(Path.of(administrator())));
        var setNamespace =
            List.of("kubectl", "config", "set-context", "--current", "--namespace", name);
        run(setNamespace, Map.of("KUBECONFIG", copy.toString()));
        return Files.readString(copy);
      } finally {
        Files.delete(copy);
      }
    } catch (IOException error) {
      throw new UncheckedIOException(error);
    }
  }

  /** Runs {@code kubectl} in this namespace and returns its output. */
  String kubectl(String... arguments) {
    return inNamespace("kubectl", arguments, Map.of());
  }

  /** Runs the Helm CLI in this namespace and returns its output. */
  String helm(String... arguments) {
    return helm(Map.of(), arguments);
  }

  String helm(Map<String, String> environment, String... arguments) {
    return inNamespace("helm", arguments, environment);
  }

  private String clusterSetting(String field) {
    var path = "jsonpath={.clusters[0].cluster." + field + "}";
    return kubectl("config", "view", "--raw", "--minify", "-o", path);
  }

  private String inNamespace(String tool, String[] arguments, Map<String, String> environment) {
    var command = new ArrayList<>(List.of(tool, "--namespace", name));
    command.addAll(List.of(arguments));
    var variables = new HashMap<>(environment);
    variables.put("KUBECONFIG", administrator());
    return run(command, variables);
  }

  private static String administrator() {
    var kubeconfig = System.getenv(KUBECONFIG_VARIABLE);
    if (kubeconfig == null) {
      throw new IllegalStateException(
          KUBECONFIG_VARIABLE + " is not set; run the tests with `just cluster-test`");
    }
    return kubeconfig;
  }

  private static String run(List<String> command, Map<String, String> environment) {
    var builder = new ProcessBuilder(command).redirectErrorStream(true);
    builder.environment().putAll(environment);
    try {
      var process = builder.start();
      var output = new String(process.getInputStream().readAllBytes(), UTF_8).strip();
      if (process.waitFor() != 0) {
        throw new AssertionError(String.join(" ", command) + " failed: " + output);
      }
      return output;
    } catch (IOException error) {
      throw new UncheckedIOException(error);
    } catch (InterruptedException error) {
      Thread.currentThread().interrupt();
      throw new IllegalStateException("interrupted during " + command.getFirst(), error);
    }
  }
}
