package dev.nthings.helm4j.repository;

import java.util.function.Consumer;

import dev.nthings.helm4j.Credentials;
import dev.nthings.helm4j.TlsOptions;
import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** Request parameters for registry login. */
public record RegistryLogin(
    @Nullable String hostname, @Nullable Credentials credentials, TlsOptions tls) {

  public RegistryLogin {
    hostname = ModelSupport.normalizeBlankToNull(hostname);
  }

  public static Builder builder() {
    return new Builder();
  }

  public static final class Builder {
    private @Nullable String hostname;
    private @Nullable Credentials credentials;
    private final TlsOptions tls = new TlsOptions();

    private Builder() {}

    public Builder hostname(String value) {
      this.hostname = value;
      return this;
    }

    public Builder credentials(Credentials value) {
      this.credentials = value;
      return this;
    }

    public Builder tls(Consumer<? super TlsOptions> configure) {
      configure.accept(tls);
      return this;
    }

    public RegistryLogin build() {
      return new RegistryLogin(hostname, credentials, tls);
    }
  }
}
