package dev.nthings.helm4j.release;

import java.util.Objects;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Releases#upgrade}. */
public final class UpgradeOptions extends DeployOptions<UpgradeOptions> {

  private boolean installIfMissing;
  private boolean cleanupOnFailure;
  private int maxHistory;
  private @Nullable ValuesPolicy valuesPolicy;

  /** Installs the release if it does not exist, or was uninstalled with {@code keepHistory}. */
  public UpgradeOptions installIfMissing() {
    installIfMissing = true;
    return this;
  }

  /** Deletes the resources that a failed upgrade created. */
  public UpgradeOptions cleanupOnFailure() {
    cleanupOnFailure = true;
    return this;
  }

  /** Deletes the oldest revisions beyond this number. Without it, Helm keeps all of them. */
  public UpgradeOptions maxHistory(int revisions) {
    maxHistory = ModelSupport.requirePositive(revisions, "revisions");
    return this;
  }

  /**
   * Selects the values that the upgrade starts from. The default is {@link ValuesPolicy#RESET} if
   * the upgrade supplies values, and {@link ValuesPolicy#RESET_THEN_REUSE} otherwise.
   */
  public UpgradeOptions valuesPolicy(ValuesPolicy policy) {
    valuesPolicy = Objects.requireNonNull(policy, "policy");
    return this;
  }
}
