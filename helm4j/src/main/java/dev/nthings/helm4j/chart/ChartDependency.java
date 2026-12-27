package dev.nthings.helm4j.chart;

import java.util.List;

/**
 * A chart that another chart declares as a dependency. A text is empty if the declaration does not
 * have it.
 *
 * @param version a version, or a range of them such as {@code ^1.4.0}
 * @param repository the address of the repository or registry
 * @param alias the name of the dependency inside the chart, if it differs
 * @param condition the path of a value that enables the dependency
 * @param tags the names of values that enable groups of dependencies
 * @param status whether the chart holds the dependency
 */
public record ChartDependency(
    String name,
    String version,
    String repository,
    String alias,
    String condition,
    List<String> tags,
    Status status) {

  public ChartDependency {
    tags = List.copyOf(tags);
  }

  /** Whether a chart holds a dependency. */
  public enum Status {
    PRESENT,
    MISSING,
    /** The chart holds a version that it does not allow. */
    WRONG_VERSION
  }
}
