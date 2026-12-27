package dev.nthings.helm4j.chart;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** Shared request options for Helm show operations. */
public record ShowRequest(@Nullable String valuesJsonPath) {

  public ShowRequest {
    valuesJsonPath = ModelSupport.normalizeBlankToNull(valuesJsonPath);
  }

  public static Builder builder() {
    return new Builder();
  }

  public static final class Builder {
    private @Nullable String valuesJsonPath;

    private Builder() {}

    public Builder valuesJsonPath(String value) {
      this.valuesJsonPath = value;
      return this;
    }

    public ShowRequest build() {
      return new ShowRequest(valuesJsonPath);
    }
  }
}
