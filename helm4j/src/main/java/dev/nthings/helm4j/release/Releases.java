package dev.nthings.helm4j.release;

import java.util.List;
import java.util.Map;
import java.util.Optional;
import java.util.function.Consumer;

import dev.nthings.helm4j.HelmException;
import dev.nthings.helm4j.chart.Chart;

import org.jspecify.annotations.Nullable;

/**
 * The operations on the releases of a namespace.
 *
 * <pre>{@code
 * var apps = helm.releases("apps");
 * apps.install("web", Chart.repository("bitnami/nginx", "21.0.0"), o -> o
 *     .createNamespace()
 *     .values(Map.of("replicaCount", 3)));
 * }</pre>
 *
 * <p>Every operation throws {@link HelmException} if it fails. Changes return when the resources of
 * the release are ready, unless their options say otherwise.
 */
public interface Releases {

  /** Installs a chart as a new release. */
  default Release install(String name, Chart chart) {
    return install(name, chart, options -> {});
  }

  /** Installs a chart as a new release. */
  Release install(String name, Chart chart, Consumer<? super InstallOptions> options);

  /** Changes a release to another chart, or to other values of the same one. */
  default Release upgrade(String name, Chart chart) {
    return upgrade(name, chart, options -> {});
  }

  /** Changes a release to another chart, or to other values of the same one. */
  Release upgrade(String name, Chart chart, Consumer<? super UpgradeOptions> options);

  /** Returns a release to its previous revision, which creates a new one. */
  default Release rollback(String name) {
    return rollback(name, options -> {});
  }

  /** Returns a release to an earlier revision, which creates a new one. */
  Release rollback(String name, Consumer<? super RollbackOptions> options);

  /** Deletes a release and its resources. */
  default Optional<ReleaseSummary> uninstall(String name) {
    return uninstall(name, options -> {});
  }

  /**
   * Deletes a release and its resources.
   *
   * @return the last state of the release, or nothing if it did not exist and the options have
   *     {@link UninstallOptions#ignoreNotFound}
   */
  Optional<ReleaseSummary> uninstall(String name, Consumer<? super UninstallOptions> options);

  /** Returns the latest revision of a release. */
  default Release get(String name) {
    return get(name, options -> {});
  }

  /** Returns a revision of a release. */
  Release get(String name, Consumer<? super GetOptions> options);

  /** Returns the values of a release merged into the defaults of its chart. */
  default Map<String, @Nullable Object> computedValues(String name) {
    return computedValues(name, options -> {});
  }

  /** Returns the values of a revision merged into the defaults of its chart. */
  Map<String, @Nullable Object> computedValues(String name, Consumer<? super GetOptions> options);

  /** Returns the revisions of a release, oldest first. */
  default List<ReleaseSummary> history(String name) {
    return history(name, options -> {});
  }

  /** Returns the revisions of a release, oldest first. */
  List<ReleaseSummary> history(String name, Consumer<? super HistoryOptions> options);

  /** Returns the latest revision of each release. */
  default List<ReleaseSummary> list() {
    return list(options -> {});
  }

  /** Returns the latest revision of the releases that the options select. */
  List<ReleaseSummary> list(Consumer<? super ListOptions> options);

  /** Runs the tests of a release. */
  default List<TestRun> test(String name) {
    return test(name, options -> {});
  }

  /**
   * Runs the tests of a release, up to the first one that fails.
   *
   * @return the tests that ran. A failed test is a result, not an exception.
   */
  List<TestRun> test(String name, Consumer<? super TestOptions> options);
}
