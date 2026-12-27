package dev.nthings.helm4j.chart;

import java.nio.file.Path;
import java.util.function.Consumer;

import dev.nthings.helm4j.internal.ModelSupport;

/**
 * A chart and the way to fetch it.
 *
 * <pre>{@code
 * Chart.local(Path.of("charts/web"));
 * Chart.repository("bitnami/nginx", "21.0.0");
 * Chart.oci("oci://registry.example.com/charts/web", o -> o
 *     .version("1.4.0")
 *     .credentials(new Credentials("robot", token)));
 * }</pre>
 *
 * <p>A chart without a version is the latest stable one.
 */
public final class Chart {

  private static final String OCI_SCHEME = "oci://";

  private final String reference;
  private final ChartOptions<?> options;

  private Chart(String reference, ChartOptions<?> options) {
    this.reference = reference;
    this.options = options;
  }

  /** A chart directory or a packaged chart on this machine. */
  public static Chart local(Path path) {
    return local(path, options -> {});
  }

  /** A chart directory or a packaged chart on this machine. */
  public static Chart local(Path path, Consumer<? super LocalChartOptions> configure) {
    var options = new LocalChartOptions();
    configure.accept(options);
    return new Chart(ModelSupport.absolute(path, "path").toString(), options);
  }

  /** The latest stable version of a chart in a repository, such as {@code bitnami/nginx}. */
  public static Chart repository(String reference) {
    return repository(reference, options -> {});
  }

  /** A version of a chart in a repository, such as {@code bitnami/nginx}. */
  public static Chart repository(String reference, String version) {
    return repository(reference, options -> options.version(version));
  }

  /**
   * A chart in a repository, such as {@code bitnami/nginx}. With {@link
   * RepositoryChartOptions#repositoryUrl}, the reference is the name of the chart alone.
   */
  public static Chart repository(
      String reference, Consumer<? super RepositoryChartOptions> configure) {
    var options = new RepositoryChartOptions();
    configure.accept(options);
    return new Chart(ModelSupport.requireNonBlank(reference, "reference"), options);
  }

  /**
   * The latest stable version of a chart in an OCI registry, such as {@code
   * oci://registry.example.com/charts/web}, or the one that the tag or digest of the reference
   * selects.
   */
  public static Chart oci(String reference) {
    return oci(reference, options -> {});
  }

  /** A version of a chart in an OCI registry. */
  public static Chart oci(String reference, String version) {
    return oci(reference, options -> options.version(version));
  }

  /** A chart in an OCI registry, such as {@code oci://registry.example.com/charts/web}. */
  public static Chart oci(String reference, Consumer<? super OciChartOptions> configure) {
    var options = new OciChartOptions();
    configure.accept(options);
    var checked = ModelSupport.requireNonBlank(reference, "reference");
    if (!checked.startsWith(OCI_SCHEME)) {
      throw new IllegalArgumentException("reference must start with " + OCI_SCHEME);
    }
    return new Chart(checked, options);
  }

  /** The reference, as Helm accepts it. */
  @Override
  public String toString() {
    return reference;
  }
}
