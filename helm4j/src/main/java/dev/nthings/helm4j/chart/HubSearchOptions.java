package dev.nthings.helm4j.chart;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Charts#searchHub}. */
public final class HubSearchOptions {

  private @Nullable String endpoint;

  /** Searches the hub at this address instead of Artifact Hub. */
  public HubSearchOptions endpoint(String url) {
    endpoint = ModelSupport.requireNonBlank(url, "url");
    return this;
  }
}
