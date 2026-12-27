package dev.nthings.helm4j.release;

/** How to simulate a change of a release. */
public enum DryRunMode {
  /** Helm only renders the chart. */
  CLIENT,
  /** The API server also checks the resources, without storing them. */
  SERVER
}
