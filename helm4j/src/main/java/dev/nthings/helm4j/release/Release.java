package dev.nthings.helm4j.release;

import java.time.Instant;
import java.util.List;
import java.util.Map;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * A revision of a release.
 *
 * @param serverSideApply whether the API server merges the changes to the resources
 * @param values the values that the user supplied, without the defaults of the chart
 * @param manifest the resources as YAML, without the hooks
 * @param notes the rendered notes of the chart, or an empty text
 */
public record Release(
    String name,
    String namespace,
    int revision,
    ReleaseStatus status,
    String description,
    Instant firstDeployed,
    Instant lastDeployed,
    String chartName,
    String chartVersion,
    String appVersion,
    Map<String, String> labels,
    boolean serverSideApply,
    Map<String, @Nullable Object> values,
    String manifest,
    List<Hook> hooks,
    String notes) {

  public Release {
    labels = Map.copyOf(labels);
    values = ModelSupport.immutableValues(values);
    hooks = List.copyOf(hooks);
  }
}
