package dev.nthings.helm4j.cluster;

import java.nio.file.Path;
import java.util.List;
import java.util.Map;
import java.util.concurrent.Callable;
import java.util.concurrent.Executors;

import dev.nthings.helm4j.ClusterConnection;
import dev.nthings.helm4j.HelmClient;
import dev.nthings.helm4j.HelmException;
import dev.nthings.helm4j.HelmException.Reason;
import dev.nthings.helm4j.ReleaseStorage;
import dev.nthings.helm4j.release.Release;
import dev.nthings.helm4j.release.ReleaseSummary;

import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.RegisterExtension;
import org.junit.jupiter.api.io.TempDir;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

@DisplayName("Connection settings of a client")
class ClientConnectionTest {

  private static final String MESSAGE = "jsonpath={.data.message}";

  @RegisterExtension final TestNamespace namespace = new TestNamespace();
  @RegisterExtension final TestNamespace otherNamespace = new TestNamespace();

  @TempDir Path directory;

  @Test
  void clientsWithDifferentKubeconfigsWorkSideBySide() throws Exception {
    var chart = TestChart.create(directory);

    var helm = connect(ClusterConnection.kubeconfigContent(namespace.kubeconfig()));
    var otherHelm = connect(ClusterConnection.kubeconfigContent(otherNamespace.kubeconfig()));

    try (var threads = Executors.newFixedThreadPool(2)) {
      var installs =
          List.<Callable<Release>>of(
              () -> install(helm, "here", chart), () -> install(otherHelm, "there", chart));
      for (var install : threads.invokeAll(installs)) {
        install.get();
      }

      assertEquals(List.of("here"), releases(helm));
      assertEquals(List.of("there"), releases(otherHelm));
    }
    assertEquals("here", namespace.kubectl("get", "configmap", "demo", "-o", MESSAGE));
    assertEquals("there", otherNamespace.kubectl("get", "configmap", "demo", "-o", MESSAGE));
  }

  @Test
  void hasOnlyThePermissionsOfTheToken() {
    var chart = TestChart.create(directory);
    var account = namespace.name() + ":deployer";
    namespace.kubectl("create", "serviceaccount", "deployer");
    namespace.kubectl(
        "create", "rolebinding", "deployer", "--clusterrole=admin", "--serviceaccount=" + account);
    var token = namespace.kubectl("create", "token", "deployer");

    var helm =
        connect(
            ClusterConnection.apiServer(
                namespace.server(), token, namespace.certificateAuthority()));
    helm.releases(namespace.name()).install("demo", chart.reference());

    var forbidden = helm.releases(otherNamespace.name());
    var error = assertThrows(HelmException.class, forbidden::list);
    var uninstall =
        assertThrows(
            HelmException.class, () -> forbidden.uninstall("demo", o -> o.ignoreNotFound()));
    assertEquals(Reason.ACCESS_DENIED, error.reason());
    assertEquals(Reason.ACCESS_DENIED, uninstall.reason());
    assertTrue(error.getMessage().contains("system:serviceaccount:" + account), error::getMessage);
    assertEquals("default", namespace.kubectl("get", "configmap", "demo", "-o", MESSAGE));
  }

  @Test
  void installsResourcesOfADefinitionInTheSameChart() {
    var group = namespace.name() + ".example.com";
    var chart =
        TestChart.create(directory)
            .with(
                "crds/widget.yaml",
                """
                apiVersion: apiextensions.k8s.io/v1
                kind: CustomResourceDefinition
                metadata:
                  name: widgets.%1$s
                spec:
                  group: %1$s
                  scope: Namespaced
                  names: {kind: Widget, plural: widgets, singular: widget}
                  versions:
                    - name: v1
                      served: true
                      storage: true
                      schema: {openAPIV3Schema: {type: object}}
                """
                    .formatted(group))
            .with(
                "templates/widget.yaml",
                """
                apiVersion: %s/v1
                kind: Widget
                metadata:
                  name: demo
                """
                    .formatted(group));

    var helm = connect(ClusterConnection.kubeconfigContent(namespace.kubeconfig()));

    try {
      install(helm, "demo", chart);

      assertEquals(
          "widget." + group + "/demo", namespace.kubectl("get", "widgets." + group, "-o", "name"));
    } finally {
      namespace.kubectl(
          "delete", "customresourcedefinition", "widgets." + group, "--ignore-not-found");
    }
  }

  @Test
  void keepsReleasesInTheSelectedStorage() {
    var chart = TestChart.create(directory);
    var connection = ClusterConnection.kubeconfigContent(namespace.kubeconfig());

    var helm = HelmClient.create(b -> b.cluster(connection).storage(ReleaseStorage.configMaps()));
    install(helm, "demo", chart);

    assertEquals("demo", namespace.helm(Map.of("HELM_DRIVER", "configmap"), "list", "--short"));
    assertEquals("", namespace.helm(Map.of("HELM_DRIVER", "secret"), "list", "--short"));
  }

  private static HelmClient connect(ClusterConnection connection) {
    return HelmClient.create(b -> b.cluster(connection));
  }

  private static Release install(HelmClient helm, String name, TestChart chart) {
    return helm.releases().install(name, chart.reference(), o -> o.values(Map.of("message", name)));
  }

  private static List<String> releases(HelmClient helm) {
    return helm.releases().list().stream().map(ReleaseSummary::name).toList();
  }
}
