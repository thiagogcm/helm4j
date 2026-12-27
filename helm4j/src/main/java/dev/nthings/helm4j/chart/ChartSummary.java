package dev.nthings.helm4j.chart;

/**
 * A version of a chart that a search found. A text is empty if the repository does not have it.
 *
 * @param name the reference for {@link Chart#repository(String, String)}, such as {@code
 *     bitnami/nginx}. A hub returns the name of the chart alone, which needs {@link
 *     RepositoryChartOptions#repositoryUrl}.
 * @param repositoryUrl the address of the repository. For a chart in an OCI registry, it is the
 *     reference for {@link Chart#oci(String, String)}.
 * @param hubUrl the web page of the chart, only from a hub
 */
public record ChartSummary(
    String name,
    String version,
    String appVersion,
    String description,
    String repositoryName,
    String repositoryUrl,
    String hubUrl) {}
