package dev.nthings.helm4j.chart;

import java.util.List;
import java.util.Map;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Charts#template}. */
public final class TemplateOptions {

  private @Nullable String namespace;
  private @Nullable Values values;
  private List<String> apiVersions = List.of();
  private boolean includeCrds;
  private boolean subchartNotes;
  private boolean enableDns;
  private boolean updateDependencies;

  /** Renders for this namespace. The default is the one that the cluster settings select. */
  public TemplateOptions namespace(String namespace) {
    this.namespace = ModelSupport.requireNonBlank(namespace, "namespace");
    return this;
  }

  /** Supplies values for the chart. They win over the values of earlier calls. */
  public TemplateOptions values(Values values) {
    this.values = this.values == null ? values : this.values.and(values);
    return this;
  }

  /** Supplies values for the chart. They win over the values of earlier calls. */
  public TemplateOptions values(Map<String, ? extends @Nullable Object> values) {
    return values(Values.of(values));
  }

  /** Lets templates find these API versions, such as {@code monitoring.coreos.com/v1}. */
  public TemplateOptions apiVersions(String... apiVersions) {
    this.apiVersions = List.of(apiVersions);
    return this;
  }

  /** Adds the custom resource definitions of the chart to the manifest. */
  public TemplateOptions includeCrds() {
    includeCrds = true;
    return this;
  }

  /** Adds the notes of subcharts to {@link RenderedChart#notes()}. */
  public TemplateOptions subchartNotes() {
    subchartNotes = true;
    return this;
  }

  /** Lets templates look up host names. */
  public TemplateOptions enableDns() {
    enableDns = true;
    return this;
  }

  /** Downloads the dependencies that the chart declares but does not hold. */
  public TemplateOptions updateDependencies() {
    updateDependencies = true;
    return this;
  }
}
