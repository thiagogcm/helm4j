package dev.nthings.helm4j.chart;

import java.util.List;

import dev.nthings.helm4j.release.Hook;

/**
 * The resources that an installation of a chart would create.
 *
 * @param manifest the resources as YAML, without the hooks
 * @param notes the rendered notes of the chart, or an empty text
 */
public record RenderedChart(String manifest, List<Hook> hooks, String notes) {

  public RenderedChart {
    hooks = List.copyOf(hooks);
  }
}
