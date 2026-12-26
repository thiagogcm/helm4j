package dev.nthings.helm4j.chart;

import java.util.List;
import java.util.Objects;

import dev.nthings.helm4j.internal.model.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * Unified result for all {@code helm show <mode>} operations. A section is {@code null} if the mode
 * leaves it out or the chart does not have it.
 */
public record ShowResult(
    ShowMode mode,
    String chartReference,
    String resolvedPath,
    @Nullable String metadataYaml,
    @Nullable String valuesYaml,
    @Nullable String readmeText,
    List<String> customResourceDefinitions,
    String rawOutput) {

  public ShowResult {
    mode = Objects.requireNonNull(mode, "mode");
    customResourceDefinitions = ModelSupport.immutableListOrEmpty(customResourceDefinitions);
  }
}
