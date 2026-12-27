package dev.nthings.helm4j.release;

import java.time.Instant;

/** The outcome of one test of a release. */
public record TestRun(String name, Status status, Instant startedAt, Instant completedAt) {

  public enum Status {
    UNKNOWN,
    RUNNING,
    SUCCEEDED,
    FAILED
  }
}
