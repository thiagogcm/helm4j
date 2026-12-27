package dev.nthings.helm4j.repository;

import java.time.Duration;
import java.util.function.Consumer;

import dev.nthings.helm4j.Credentials;
import dev.nthings.helm4j.TlsOptions;
import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** Request parameters for adding a chart repository. */
public record AddRepository(
    @Nullable String name,
    @Nullable String url,
    @Nullable Credentials credentials,
    TlsOptions tls,
    boolean passCredentialsToAllHosts,
    boolean forceUpdate,
    boolean allowDeprecatedRepositories,
    @Nullable Duration timeout) {

  public AddRepository {
    name = ModelSupport.normalizeBlankToNull(name);
    url = ModelSupport.normalizeBlankToNull(url);
  }

  public static Builder builder() {
    return new Builder();
  }

  public static final class Builder {
    private @Nullable String name;
    private @Nullable String url;
    private @Nullable Credentials credentials;
    private final TlsOptions tls = new TlsOptions();
    private boolean passCredentialsToAllHosts;
    private boolean forceUpdate;
    private boolean allowDeprecatedRepositories;
    private @Nullable Duration timeout;

    private Builder() {}

    public Builder name(String value) {
      this.name = value;
      return this;
    }

    public Builder url(String value) {
      this.url = value;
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

    public Builder passCredentialsToAllHosts(boolean value) {
      this.passCredentialsToAllHosts = value;
      return this;
    }

    public Builder forceUpdate(boolean value) {
      this.forceUpdate = value;
      return this;
    }

    public Builder allowDeprecatedRepositories(boolean value) {
      this.allowDeprecatedRepositories = value;
      return this;
    }

    public Builder timeout(Duration value) {
      this.timeout = value;
      return this;
    }

    public AddRepository build() {
      return new AddRepository(
          name,
          url,
          credentials,
          tls,
          passCredentialsToAllHosts,
          forceUpdate,
          allowDeprecatedRepositories,
          timeout);
    }
  }
}
