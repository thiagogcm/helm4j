package dev.nthings.helm4j.chart;

import java.util.function.Consumer;

import dev.nthings.helm4j.TlsOptions;
import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** Request parameters for pushing a packaged chart to an OCI registry. */
public record PushRequest(
    @Nullable String chartReference, @Nullable String remote, TlsOptions tls) {

  public PushRequest {
    chartReference = ModelSupport.normalizeBlankToNull(chartReference);
    remote = ModelSupport.normalizeBlankToNull(remote);
  }

  public static Builder builder() {
    return new Builder();
  }

  public static final class Builder {
    private @Nullable String chartReference;
    private @Nullable String remote;
    private final TlsOptions tls = new TlsOptions();

    private Builder() {}

    public Builder chartReference(String value) {
      this.chartReference = value;
      return this;
    }

    public Builder remote(String value) {
      this.remote = value;
      return this;
    }

    public Builder tls(Consumer<? super TlsOptions> configure) {
      configure.accept(tls);
      return this;
    }

    public PushRequest build() {
      return new PushRequest(chartReference, remote, tls);
    }
  }
}
