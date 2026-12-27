package dev.nthings.helm4j.chart;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Chart#repository(String, java.util.function.Consumer)}. */
public final class RepositoryChartOptions extends RemoteChartOptions<RepositoryChartOptions> {

  private @Nullable String repositoryUrl;

  RepositoryChartOptions() {}

  /** Finds the chart in the repository at this address, which needs no name in Helm. */
  public RepositoryChartOptions repositoryUrl(String repositoryUrl) {
    this.repositoryUrl = ModelSupport.requireNonBlank(repositoryUrl, "repositoryUrl");
    return this;
  }
}
