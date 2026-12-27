package dev.nthings.helm4j.release;

import java.time.Duration;
import java.util.Objects;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Releases#uninstall}. */
public final class UninstallOptions {

  private boolean dryRun;
  private @Nullable WaitMode waitMode;
  private @Nullable Duration timeout;
  private @Nullable String description;
  private boolean disableHooks;
  private boolean keepHistory;
  private boolean ignoreNotFound;
  private @Nullable DeletionPropagation deletionPropagation;

  /** Simulates the uninstall. The result is the current revision. */
  public UninstallOptions dryRun() {
    dryRun = true;
    return this;
  }

  /** Changes what to wait for. By default, it waits until the resources are gone. */
  public UninstallOptions waitMode(WaitMode mode) {
    waitMode = Objects.requireNonNull(mode, "mode");
    return this;
  }

  /** Limits each wait, such as the one for a hook. The default is 5 minutes. */
  public UninstallOptions timeout(Duration timeout) {
    this.timeout = ModelSupport.requirePositive(timeout, "timeout");
    return this;
  }

  /** Describes the uninstall in the history of the release. */
  public UninstallOptions description(String description) {
    this.description = Objects.requireNonNull(description, "description");
    return this;
  }

  public UninstallOptions disableHooks() {
    disableHooks = true;
    return this;
  }

  /** Keeps the revisions of the release, so that a rollback can bring it back. */
  public UninstallOptions keepHistory() {
    keepHistory = true;
    return this;
  }

  /** Returns an empty result instead of a failure if the release does not exist. */
  public UninstallOptions ignoreNotFound() {
    ignoreNotFound = true;
    return this;
  }

  /** Changes how to delete dependents. The default is {@link DeletionPropagation#BACKGROUND}. */
  public UninstallOptions deletionPropagation(DeletionPropagation propagation) {
    deletionPropagation = Objects.requireNonNull(propagation, "propagation");
    return this;
  }
}
