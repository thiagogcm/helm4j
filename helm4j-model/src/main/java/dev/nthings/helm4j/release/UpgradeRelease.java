package dev.nthings.helm4j.release;

import java.time.Duration;
import java.util.Map;
import java.util.Objects;

import dev.nthings.helm4j.chart.ChartRef;
import dev.nthings.helm4j.chart.ChartSource;
import dev.nthings.helm4j.internal.model.ModelSupport;

import org.jspecify.annotations.Nullable;

/** Request parameters for upgrading an existing release. */
public record UpgradeRelease(
    @Nullable String releaseName,
    ChartRef chart,
    ChartSource source,
    @Nullable String namespace,
    boolean install,
    boolean createNamespace,
    @Nullable DryRunMode dryRun,
    @Nullable WaitMode waitMode,
    boolean waitForJobs,
    @Nullable Duration timeout,
    @Nullable String description,
    boolean rollbackOnFailure,
    boolean skipCrds,
    boolean disableHooks,
    boolean disableOpenApiValidation,
    boolean forceReplace,
    boolean subNotes,
    boolean enableDns,
    boolean takeOwnership,
    boolean dependencyUpdate,
    boolean cleanupOnFail,
    int maxHistory,
    boolean reuseValues,
    boolean resetValues,
    boolean resetThenReuseValues,
    @Nullable ApplyStrategy applyStrategy,
    Map<String, @Nullable Object> values,
    Map<String, String> labels) {

  public UpgradeRelease {
    releaseName = ModelSupport.normalizeBlankToNull(releaseName);
    chart = Objects.requireNonNull(chart, "chart");
    source = Objects.requireNonNullElseGet(source, ChartSource::defaults);
    namespace = ModelSupport.normalizeBlankToNull(namespace);
    description = ModelSupport.normalizeBlankToNull(description);
    values = ModelSupport.immutableValuesOrEmpty(values);
    labels = ModelSupport.immutableMapOrEmpty(labels);
  }

  public static Builder builder() {
    return new Builder();
  }

  public static final class Builder {
    private @Nullable String releaseName;
    private @Nullable ChartRef chart;
    private @Nullable ChartSource source;
    private @Nullable String namespace;
    private boolean install;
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
    private boolean subNotes;
    private boolean enableDns;
    private boolean takeOwnership;
    private boolean dependencyUpdate;
    private boolean cleanupOnFail;
    private int maxHistory;
    private boolean reuseValues;
    private boolean resetValues;
    private boolean resetThenReuseValues;
    private @Nullable ApplyStrategy applyStrategy;
    private @Nullable Map<String, @Nullable Object> values;
    private @Nullable Map<String, String> labels;

    private Builder() {}

    public Builder releaseName(String value) {
      this.releaseName = value;
      return this;
    }

    public Builder chart(ChartRef value) {
      this.chart = value;
      return this;
    }

    public Builder source(ChartSource value) {
      this.source = value;
      return this;
    }

    public Builder namespace(String value) {
      this.namespace = value;
      return this;
    }

    /** Installs the release if it does not exist, or if it is uninstalled with its history kept. */
    public Builder install(boolean value) {
      this.install = value;
      return this;
    }

    /** Creates the namespace of the release when {@link #install(boolean)} installs it. */
    public Builder createNamespace(boolean value) {
      this.createNamespace = value;
      return this;
    }

    public Builder dryRun(DryRunMode value) {
      this.dryRun = value;
      return this;
    }

    public Builder waitMode(WaitMode value) {
      this.waitMode = value;
      return this;
    }

    public Builder waitForJobs(boolean value) {
      this.waitForJobs = value;
      return this;
    }

    public Builder timeout(Duration value) {
      this.timeout = value;
      return this;
    }

    public Builder description(String value) {
      this.description = value;
      return this;
    }

    public Builder rollbackOnFailure(boolean value) {
      this.rollbackOnFailure = value;
      return this;
    }

    public Builder skipCrds(boolean value) {
      this.skipCrds = value;
      return this;
    }

    public Builder disableHooks(boolean value) {
      this.disableHooks = value;
      return this;
    }

    public Builder disableOpenApiValidation(boolean value) {
      this.disableOpenApiValidation = value;
      return this;
    }

    public Builder forceReplace(boolean value) {
      this.forceReplace = value;
      return this;
    }

    public Builder subNotes(boolean value) {
      this.subNotes = value;
      return this;
    }

    public Builder enableDns(boolean value) {
      this.enableDns = value;
      return this;
    }

    public Builder takeOwnership(boolean value) {
      this.takeOwnership = value;
      return this;
    }

    public Builder dependencyUpdate(boolean value) {
      this.dependencyUpdate = value;
      return this;
    }

    public Builder cleanupOnFail(boolean value) {
      this.cleanupOnFail = value;
      return this;
    }

    public Builder maxHistory(int value) {
      this.maxHistory = value;
      return this;
    }

    public Builder reuseValues(boolean value) {
      this.reuseValues = value;
      return this;
    }

    public Builder resetValues(boolean value) {
      this.resetValues = value;
      return this;
    }

    public Builder resetThenReuseValues(boolean value) {
      this.resetThenReuseValues = value;
      return this;
    }

    /** Changes how the release applies resources. Without it, the release keeps its strategy. */
    public Builder applyStrategy(ApplyStrategy value) {
      this.applyStrategy = value;
      return this;
    }

    public Builder values(Map<String, @Nullable Object> value) {
      this.values = value;
      return this;
    }

    public Builder labels(Map<String, String> value) {
      this.labels = value;
      return this;
    }

    public UpgradeRelease build() {
      return new UpgradeRelease(
          releaseName,
          Objects.requireNonNull(chart, "chart"),
          source,
          namespace,
          install,
          createNamespace,
          dryRun,
          waitMode,
          waitForJobs,
          timeout,
          description,
          rollbackOnFailure,
          skipCrds,
          disableHooks,
          disableOpenApiValidation,
          forceReplace,
          subNotes,
          enableDns,
          takeOwnership,
          dependencyUpdate,
          cleanupOnFail,
          maxHistory,
          reuseValues,
          resetValues,
          resetThenReuseValues,
          applyStrategy,
          values,
          labels);
    }
  }
}
