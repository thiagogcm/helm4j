package dev.nthings.helm4j.chart;

import java.util.Map;

import org.jspecify.annotations.Nullable;

/** The options of {@link Charts#lint}. */
public final class LintOptions {

  private @Nullable Values values;
  private boolean strict;
  private boolean withSubcharts;

  /** Supplies values for the chart. They win over the values of earlier calls. */
  public LintOptions values(Values values) {
    this.values = this.values == null ? values : this.values.and(values);
    return this;
  }

  /** Supplies values for the chart. They win over the values of earlier calls. */
  public LintOptions values(Map<String, ? extends @Nullable Object> values) {
    return values(Values.of(values));
  }

  /** Lets a chart with warnings fail. */
  public LintOptions strict() {
    strict = true;
    return this;
  }

  /** Checks the charts in the directory {@code charts} too. */
  public LintOptions withSubcharts() {
    withSubcharts = true;
    return this;
  }
}
