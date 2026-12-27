package dev.nthings.helm4j.release;

import java.time.Duration;
import java.util.Map;
import java.util.Objects;

import dev.nthings.helm4j.chart.Values;
import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * The options that an install and an upgrade share.
 *
 * @param <T> the kind of options that the methods return
 */
public abstract sealed class DeployOptions<T extends DeployOptions<T>>
    permits InstallOptions, UpgradeOptions {

  private @Nullable Values values;
  private boolean createNamespace;
  private @Nullable DryRunMode dryRun;
  private @Nullable WaitMode waitMode;
  private boolean waitForJobs;
  private @Nullable Duration timeout;
  private @Nullable String description;
  private boolean rollbackOnFailure;
  private boolean skipCrds;
  private boolean disableHooks;
  private boolean disableOpenApiValidation;
  private boolean forceReplace;
  private @Nullable ApplyStrategy applyStrategy;
  private boolean subchartNotes;
  private boolean enableDns;
  private boolean takeOwnership;
  private boolean updateDependencies;
  private Map<String, String> labels = Map.of();

  DeployOptions() {}

  /** Supplies values for the chart. They win over the values of earlier calls. */
  public T values(Values values) {
    this.values = this.values == null ? values : this.values.and(values);
    return self();
  }

  /** Supplies values for the chart. They win over the values of earlier calls. */
  public T values(Map<String, ? extends @Nullable Object> values) {
    return values(Values.of(values));
  }

  /** Creates the namespace of a new release if it is missing. */
  public T createNamespace() {
    createNamespace = true;
    return self();
  }

  /** Simulates the change. The result is the release that it would create. */
  public T dryRun(DryRunMode mode) {
    dryRun = Objects.requireNonNull(mode, "mode");
    return self();
  }

  /** Changes what to wait for. The default is {@link WaitMode#WATCHER}. */
  public T waitMode(WaitMode mode) {
    waitMode = Objects.requireNonNull(mode, "mode");
    return self();
  }

  /** Waits until the jobs of the chart are complete, too. */
  public T waitForJobs() {
    waitForJobs = true;
    return self();
  }

  /** Limits each wait, such as the one for a hook. The default is 5 minutes. */
  public T timeout(Duration timeout) {
    this.timeout = ModelSupport.requirePositive(timeout, "timeout");
    return self();
  }

  /** Describes the revision in the history of the release. */
  public T description(String description) {
    this.description = Objects.requireNonNull(description, "description");
    return self();
  }

  /** Undoes the change if it fails: removes a new release, and rolls back an existing one. */
  public T rollbackOnFailure() {
    rollbackOnFailure = true;
    return self();
  }

  /** Leaves out the custom resource definitions of the chart. */
  public T skipCrds() {
    skipCrds = true;
    return self();
  }

  public T disableHooks() {
    disableHooks = true;
    return self();
  }

  /** Accepts resources that do not match the schema of the API server. */
  public T disableOpenApiValidation() {
    disableOpenApiValidation = true;
    return self();
  }

  /** Replaces resources instead of merging the changes. It needs client-side apply. */
  public T forceReplace() {
    forceReplace = true;
    return self();
  }

  /**
   * Changes how to apply resources. The default is {@link ApplyStrategy#SERVER_SIDE} for a new
   * release, and the earlier strategy for an existing one.
   */
  public T applyStrategy(ApplyStrategy strategy) {
    applyStrategy = Objects.requireNonNull(strategy, "strategy");
    return self();
  }

  /** Adds the notes of subcharts to {@link Release#notes()}. */
  public T subchartNotes() {
    subchartNotes = true;
    return self();
  }

  /** Lets templates look up host names. */
  public T enableDns() {
    enableDns = true;
    return self();
  }

  /** Takes over existing resources that belong to no release, or to another one. */
  public T takeOwnership() {
    takeOwnership = true;
    return self();
  }

  /** Downloads the dependencies that the chart declares but does not hold. */
  public T updateDependencies() {
    updateDependencies = true;
    return self();
  }

  /** Attaches labels to the revision, which {@link ListOptions#selector} can select. */
  public T labels(Map<String, String> labels) {
    this.labels = Map.copyOf(labels);
    return self();
  }

  @SuppressWarnings("unchecked") // Each subclass names itself as T.
  private T self() {
    return (T) this;
  }
}
