package dev.nthings.helm4j.release;

import java.time.Duration;
import java.util.Objects;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Releases#rollback}. */
public final class RollbackOptions {

  private int revision;
  private @Nullable DryRunMode dryRun;
  private @Nullable WaitMode waitMode;
  private boolean waitForJobs;
  private @Nullable Duration timeout;
  private @Nullable String description;
  private boolean disableHooks;
  private boolean forceReplace;
  private @Nullable ApplyStrategy applyStrategy;
  private boolean cleanupOnFailure;
  private int maxHistory;

  /** Selects the revision to return to. The default is the one before the current one. */
  public RollbackOptions revision(int revision) {
    this.revision = ModelSupport.requirePositive(revision, "revision");
    return this;
  }

  /** Simulates the change. The result is the current revision. */
  public RollbackOptions dryRun(DryRunMode mode) {
    dryRun = Objects.requireNonNull(mode, "mode");
    return this;
  }

  /** Changes what to wait for. The default is {@link WaitMode#WATCHER}. */
  public RollbackOptions waitMode(WaitMode mode) {
    waitMode = Objects.requireNonNull(mode, "mode");
    return this;
  }

  /** Waits until the jobs of the chart are complete, too. */
  public RollbackOptions waitForJobs() {
    waitForJobs = true;
    return this;
  }

  /** Limits each wait, such as the one for a hook. The default is 5 minutes. */
  public RollbackOptions timeout(Duration timeout) {
    this.timeout = ModelSupport.requirePositive(timeout, "timeout");
    return this;
  }

  /** Describes the new revision in the history of the release. */
  public RollbackOptions description(String description) {
    this.description = Objects.requireNonNull(description, "description");
    return this;
  }

  public RollbackOptions disableHooks() {
    disableHooks = true;
    return this;
  }

  /** Replaces resources instead of merging the changes. It needs client-side apply. */
  public RollbackOptions forceReplace() {
    forceReplace = true;
    return this;
  }

  /** Changes how to apply resources. The default is the strategy of the target revision. */
  public RollbackOptions applyStrategy(ApplyStrategy strategy) {
    applyStrategy = Objects.requireNonNull(strategy, "strategy");
    return this;
  }

  /** Deletes the resources that a failed rollback created. */
  public RollbackOptions cleanupOnFailure() {
    cleanupOnFailure = true;
    return this;
  }

  /** Deletes the oldest revisions beyond this number. Without it, Helm keeps all of them. */
  public RollbackOptions maxHistory(int revisions) {
    maxHistory = ModelSupport.requirePositive(revisions, "revisions");
    return this;
  }
}
