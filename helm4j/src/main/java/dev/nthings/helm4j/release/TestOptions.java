package dev.nthings.helm4j.release;

import java.time.Duration;
import java.util.List;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Releases#test}. */
public final class TestOptions {

  private @Nullable Duration timeout;
  private List<String> only = List.of();

  /** Limits the time of each test. The default is 5 minutes. */
  public TestOptions timeout(Duration timeout) {
    this.timeout = ModelSupport.requirePositive(timeout, "timeout");
    return this;
  }

  /** Runs only the tests with these names. */
  public TestOptions only(String... names) {
    only = List.of(names);
    return this;
  }
}
