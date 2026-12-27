package dev.nthings.helm4j.chart;

import java.nio.file.Path;
import java.util.function.Consumer;

import dev.nthings.helm4j.TlsOptions;
import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Charts#updateDependencies} and {@link Charts#buildDependencies}. */
public final class DependencyOptions {

  private boolean skipRefresh;
  private boolean verify;
  private @Nullable Path keyring;
  private final TlsOptions tls = new TlsOptions();

  /** Uses the indexes of the repositories that Helm has already downloaded. */
  public DependencyOptions skipRefresh() {
    skipRefresh = true;
    return this;
  }

  /** Requires a valid signature of each chart by a key in the GnuPG keyring of the user. */
  public DependencyOptions verify() {
    verify = true;
    return this;
  }

  /** Requires a valid signature of each chart by a key in this keyring. */
  public DependencyOptions verify(Path keyring) {
    this.keyring = ModelSupport.absolute(keyring, "keyring");
    return verify();
  }

  /** Changes how to connect to OCI registries. A repository has its own settings. */
  public DependencyOptions tls(Consumer<? super TlsOptions> configure) {
    configure.accept(tls);
    return this;
  }
}
