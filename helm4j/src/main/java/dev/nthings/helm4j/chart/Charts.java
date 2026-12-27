package dev.nthings.helm4j.chart;

import java.nio.file.Path;
import java.util.List;
import java.util.function.Consumer;

import dev.nthings.helm4j.HelmException;

/**
 * The operations on charts.
 *
 * <pre>{@code
 * var details = helm.charts().inspect(Chart.repository("bitnami/nginx"));
 * var rendered = helm.charts().template("web", Chart.local(directory), o -> o
 *     .values(Map.of("replicaCount", 3)));
 * }</pre>
 *
 * <p>Every operation throws {@link HelmException} if it fails. None of them needs a cluster.
 */
public interface Charts {

  /** Reads the metadata, the default values, the readme, and the definitions in a chart. */
  ChartDetails inspect(Chart chart);

  /** Renders the resources that an installation would create. */
  default RenderedChart template(String releaseName, Chart chart) {
    return template(releaseName, chart, options -> {});
  }

  /** Renders the resources that an installation would create. */
  RenderedChart template(
      String releaseName, Chart chart, Consumer<? super TemplateOptions> options);

  /** Checks a chart directory or a packaged chart for mistakes. */
  default LintReport lint(Path chart) {
    return lint(chart, options -> {});
  }

  /**
   * Checks a chart directory or a packaged chart for mistakes.
   *
   * @return the findings. A chart with mistakes is a result, not an exception.
   */
  LintReport lint(Path chart, Consumer<? super LintOptions> options);

  /** Packages a chart directory into the working directory. */
  default Path packageChart(Path directory) {
    return packageChart(directory, options -> {});
  }

  /**
   * Packages a chart directory.
   *
   * @return the archive
   */
  Path packageChart(Path directory, Consumer<? super PackageOptions> options);

  /** Downloads a chart into a directory, which it creates if necessary. */
  default Path pull(Chart chart, Path directory) {
    return pull(chart, directory, options -> {});
  }

  /**
   * Downloads a chart into a directory, which it creates if necessary.
   *
   * @return the archive or, with {@link PullOptions#unpack}, the chart directory
   */
  Path pull(Chart chart, Path directory, Consumer<? super PullOptions> options);

  /** Uploads a packaged chart to an OCI registry. */
  default PushedChart push(Path archive, String registry) {
    return push(archive, registry, options -> {});
  }

  /**
   * Uploads a packaged chart to an OCI registry.
   *
   * @param registry where to put the chart, without its name, such as {@code
   *     oci://registry.example.com/charts}
   */
  PushedChart push(Path archive, String registry, Consumer<? super PushOptions> options);

  /** Returns the dependencies that a chart directory declares, and whether it holds them. */
  default List<ChartDependency> dependencies(Path directory) {
    return inspect(Chart.local(directory)).dependencies();
  }

  /** Downloads the latest dependencies that a chart allows, and writes its lock file. */
  default List<ChartDependency> updateDependencies(Path directory) {
    return updateDependencies(directory, options -> {});
  }

  /** Downloads the latest dependencies that a chart allows, and writes its lock file. */
  List<ChartDependency> updateDependencies(
      Path directory, Consumer<? super DependencyOptions> options);

  /**
   * Downloads the dependencies that the lock file of a chart names. Without a lock file, it does
   * the same as {@link #updateDependencies(Path)}.
   */
  default List<ChartDependency> buildDependencies(Path directory) {
    return buildDependencies(directory, options -> {});
  }

  /**
   * Downloads the dependencies that the lock file of a chart names. Without a lock file, it does
   * the same as {@link #updateDependencies(Path, Consumer)}.
   */
  List<ChartDependency> buildDependencies(
      Path directory, Consumer<? super DependencyOptions> options);

  /** Finds the latest stable version of charts in the repositories that Helm knows by name. */
  default List<ChartSummary> searchRepositories(String keyword) {
    return searchRepositories(keyword, options -> {});
  }

  /**
   * Finds charts in the repositories that Helm knows by name. It searches the indexes that the
   * latest update of the repositories downloaded.
   *
   * @param keyword a part of the name, the description, or a keyword of the chart. An empty text
   *     finds every chart.
   * @return the best match first
   */
  List<ChartSummary> searchRepositories(
      String keyword, Consumer<? super RepositorySearchOptions> options);

  /** Finds charts on <a href="https://artifacthub.io">Artifact Hub</a>. */
  default List<ChartSummary> searchHub(String keyword) {
    return searchHub(keyword, options -> {});
  }

  /** Finds charts on <a href="https://artifacthub.io">Artifact Hub</a> or another hub. */
  List<ChartSummary> searchHub(String keyword, Consumer<? super HubSearchOptions> options);
}
