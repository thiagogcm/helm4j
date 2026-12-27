package dev.nthings.helm4j.release;

import dev.nthings.helm4j.internal.ModelSupport;

/** The options of {@link Releases#history}. */
public final class HistoryOptions {

  private int max;

  /** Limits the result to the latest revisions. */
  public HistoryOptions max(int revisions) {
    max = ModelSupport.requirePositive(revisions, "revisions");
    return this;
  }
}
