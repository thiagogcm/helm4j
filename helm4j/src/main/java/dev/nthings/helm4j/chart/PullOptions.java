package dev.nthings.helm4j.chart;

/** The options of {@link Charts#pull}. */
public final class PullOptions {

  private boolean unpack;

  /** Unpacks the archive into a directory with the name of the chart, which must not exist. */
  public PullOptions unpack() {
    unpack = true;
    return this;
  }
}
