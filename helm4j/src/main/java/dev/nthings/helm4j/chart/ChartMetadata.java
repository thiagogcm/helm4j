package dev.nthings.helm4j.chart;

import java.util.List;
import java.util.Map;

/**
 * The content of a {@code Chart.yaml}. A text is empty if the file does not have it.
 *
 * @param apiVersion the version of the chart format, such as {@code v2}
 * @param appVersion the version of the application that the chart installs
 * @param kubeVersion the range of Kubernetes versions that the chart supports
 * @param home the address of the project
 * @param icon the address of an image
 * @param sources the addresses of the source code
 */
public record ChartMetadata(
    String apiVersion,
    String name,
    String version,
    String appVersion,
    Type type,
    String description,
    String kubeVersion,
    String home,
    String icon,
    List<String> sources,
    List<String> keywords,
    List<Maintainer> maintainers,
    Map<String, String> annotations,
    boolean deprecated) {

  public ChartMetadata {
    sources = List.copyOf(sources);
    keywords = List.copyOf(keywords);
    maintainers = List.copyOf(maintainers);
    annotations = Map.copyOf(annotations);
  }

  /** What a chart is for. */
  public enum Type {
    /** The chart can be installed. */
    APPLICATION,
    /** The chart only holds templates for other charts. */
    LIBRARY
  }

  /** A person or an organization behind a chart. A text is empty if the chart does not have it. */
  public record Maintainer(String name, String email, String url) {}
}
