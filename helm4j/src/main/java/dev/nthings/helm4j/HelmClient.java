package dev.nthings.helm4j;

import java.util.function.Consumer;

import dev.nthings.helm4j.chart.Charts;
import dev.nthings.helm4j.internal.NativeHelmClient;
import dev.nthings.helm4j.release.Releases;
import dev.nthings.helm4j.repository.Registries;
import dev.nthings.helm4j.repository.Repositories;

/**
 * The entry point to Helm.
 *
 * <pre>{@code
 * var helm = HelmClient.create();
 * var release = helm.releases("apps").install("web", Chart.repository("bitnami/nginx"));
 * }</pre>
 *
 * <p>Threads can share a client. It holds no resources, so there is nothing to close.
 */
public interface HelmClient {

  /**
   * Creates a client that makes the same choices as the Helm CLI.
   *
   * @throws HelmException if the native library is missing or does not fit the platform
   */
  static HelmClient create() {
    return create(options -> {});
  }

  /**
   * Creates a client with its own settings.
   *
   * @throws HelmException if the native library is missing or does not fit the platform
   */
  static HelmClient create(Consumer<HelmClientOptions> configure) {
    var options = new HelmClientOptions();
    configure.accept(options);
    return new NativeHelmClient(options.cluster, options.storage, options.files);
  }

  /** The operations on releases in the namespace that the cluster settings select. */
  Releases releases();

  /** The operations on releases in a namespace. */
  Releases releases(String namespace);

  /** The operations on charts. */
  Charts charts();

  /** The chart repositories that Helm knows by name. */
  Repositories repositories();

  /** The logins to OCI registries. */
  Registries registries();

  /** The versions of the native library and of Helm. */
  VersionInfo version();
}
