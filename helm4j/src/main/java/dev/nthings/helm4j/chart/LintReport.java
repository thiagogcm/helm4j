package dev.nthings.helm4j.chart;

import java.util.List;

/**
 * The findings of {@link Charts#lint}.
 *
 * @param passed whether there are no errors or, with {@link LintOptions#strict}, no warnings either
 */
public record LintReport(boolean passed, List<LintMessage> messages) {

  public LintReport {
    messages = List.copyOf(messages);
  }
}
