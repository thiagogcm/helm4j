package dev.nthings.helm4j.chart;

import java.nio.file.Path;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * The options that every kind of {@link Chart} has.
 *
 * @param <T> the kind of options that the methods return
 */
public abstract sealed class ChartOptions<T extends ChartOptions<T>>
    permits LocalChartOptions, RemoteChartOptions {

  private boolean verify;
  private @Nullable Path keyring;

  ChartOptions() {}

  /** Requires a valid signature of the chart by a key in the GnuPG keyring of the user. */
  public T verify() {
    verify = true;
    return self();
  }

  /** Requires a valid signature of the chart by a key in this keyring. */
  public T verify(Path keyring) {
    this.keyring = ModelSupport.absolute(keyring, "keyring");
    return verify();
  }

  @SuppressWarnings("unchecked") // Each subclass names itself as T.
  final T self() {
    return (T) this;
  }
}
