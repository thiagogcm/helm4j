package dev.nthings.helm4j.chart;

/**
 * A finding in a chart.
 *
 * @param path the file or directory in the chart, or an empty text for the chart as a whole
 */
public record LintMessage(Severity severity, String path, String message) {

  /** How much a finding matters. */
  public enum Severity {
    /** A recommendation. */
    INFO,
    /** The chart does not follow a convention, but likely works. */
    WARNING,
    /** The chart likely does not work. */
    ERROR
  }
}
