package dev.nthings.helm4j.chart;

import java.util.List;

/**
 * What a chart says about itself. A text is empty if the chart does not have it.
 *
 * @param values the default values as YAML, with the comments of the author
 * @param customResourceDefinitions the content of each file with definitions, as YAML
 */
public record ChartDetails(
    ChartMetadata metadata,
    List<ChartDependency> dependencies,
    String values,
    String readme,
    List<String> customResourceDefinitions) {

  public ChartDetails {
    dependencies = List.copyOf(dependencies);
    customResourceDefinitions = List.copyOf(customResourceDefinitions);
  }
}
