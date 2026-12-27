package dev.nthings.helm4j.chart;

import java.util.Objects;
import java.util.function.Consumer;

import dev.nthings.helm4j.Credentials;
import dev.nthings.helm4j.TlsOptions;

import org.jspecify.annotations.Nullable;

/** The options of {@link Charts#push}. */
public final class PushOptions {

  private @Nullable Credentials credentials;
  private final TlsOptions tls = new TlsOptions();

  /** Logs in to the registry. The default is the login that {@code helm.registries()} saved. */
  public PushOptions credentials(Credentials credentials) {
    this.credentials = Objects.requireNonNull(credentials, "credentials");
    return this;
  }

  /** Changes how to connect to the registry. */
  public PushOptions tls(Consumer<? super TlsOptions> configure) {
    configure.accept(tls);
    return this;
  }
}
