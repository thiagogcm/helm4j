package dev.nthings.helm4j.chart;

import java.util.Objects;
import java.util.function.Consumer;

import dev.nthings.helm4j.Credentials;
import dev.nthings.helm4j.TlsOptions;
import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * The options of charts that Helm downloads.
 *
 * @param <T> the kind of options that the methods return
 */
public abstract sealed class RemoteChartOptions<T extends RemoteChartOptions<T>>
    extends ChartOptions<T> permits OciChartOptions, RepositoryChartOptions {

  private @Nullable String version;
  private boolean includePreReleases;
  private @Nullable Credentials credentials;
  private boolean passCredentialsToAllHosts;
  private final TlsOptions tls = new TlsOptions();

  RemoteChartOptions() {}

  /** Selects a version, or the latest one in a range such as {@code ^1.4.0}. */
  public T version(String version) {
    this.version = ModelSupport.requireNonBlank(version, "version");
    return self();
  }

  /**
   * Lets the latest version be a pre-release. It has no effect if the version, or the tag or digest
   * of an OCI reference, selects one.
   */
  public T includePreReleases() {
    includePreReleases = true;
    return self();
  }

  /**
   * Logs in to the host of the chart. Other hosts, such as the registries of its dependencies, get
   * the login that {@code helm.registries()} saved.
   */
  public T credentials(Credentials credentials) {
    this.credentials = Objects.requireNonNull(credentials, "credentials");
    return self();
  }

  /**
   * Sends the credentials to every host, including the ones that the dependencies of the chart
   * name. Use it only with charts that you trust.
   */
  public T passCredentialsToAllHosts() {
    passCredentialsToAllHosts = true;
    return self();
  }

  /** Changes how to connect to the host of the chart. */
  public T tls(Consumer<? super TlsOptions> configure) {
    configure.accept(tls);
    return self();
  }
}
