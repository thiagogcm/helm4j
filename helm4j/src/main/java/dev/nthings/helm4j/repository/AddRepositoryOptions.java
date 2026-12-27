package dev.nthings.helm4j.repository;

import java.time.Duration;
import java.util.Objects;
import java.util.function.Consumer;

import dev.nthings.helm4j.Credentials;
import dev.nthings.helm4j.TlsOptions;
import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Repositories#add}. */
public final class AddRepositoryOptions {

  private @Nullable Credentials credentials;
  private boolean passCredentialsToAllHosts;
  private final TlsOptions tls = new TlsOptions();
  private @Nullable Duration timeout;
  private boolean overwrite;

  /** Saves a login along with the repository. */
  public AddRepositoryOptions credentials(Credentials credentials) {
    this.credentials = Objects.requireNonNull(credentials, "credentials");
    return this;
  }

  /**
   * Sends the credentials to every host that the index of the repository names. Use it only with
   * repositories that you trust.
   */
  public AddRepositoryOptions passCredentialsToAllHosts() {
    passCredentialsToAllHosts = true;
    return this;
  }

  /** Changes how to connect to the repository. */
  public AddRepositoryOptions tls(Consumer<? super TlsOptions> configure) {
    configure.accept(tls);
    return this;
  }

  /** Limits the download of the index. The default is 2 minutes. */
  public AddRepositoryOptions timeout(Duration timeout) {
    this.timeout = ModelSupport.requirePositive(timeout, "timeout");
    return this;
  }

  /** Replaces a repository of the same name that has other settings. */
  public AddRepositoryOptions overwrite() {
    overwrite = true;
    return this;
  }
}
