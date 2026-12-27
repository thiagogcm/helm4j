package dev.nthings.helm4j.release;

/** Which values an upgrade starts from, before it applies its own. */
public enum ValuesPolicy {
  /** The defaults of the new chart. */
  RESET,
  /** The defaults of the old chart and the values of the current revision. */
  REUSE,
  /** The defaults of the new chart and the values of the current revision. */
  RESET_THEN_REUSE
}
