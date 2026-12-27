package dev.nthings.helm4j.release;

import dev.nthings.helm4j.internal.ModelSupport;

/** The options of {@link Releases#get} and {@link Releases#computedValues}. */
public final class GetOptions {

  private int revision;

  /** Selects a revision. The default is the latest one. */
  public GetOptions revision(int revision) {
    this.revision = ModelSupport.requirePositive(revision, "revision");
    return this;
  }
}
