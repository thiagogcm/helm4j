package dev.nthings.helm4j.release;

import java.util.Map;

import dev.nthings.helm4j.internal.model.ModelSupport;

import org.jspecify.annotations.Nullable;

/** Result of `helm get values`. */
public record GetValuesResult(Map<String, @Nullable Object> values) {

  public GetValuesResult {
    values = ModelSupport.immutableValuesOrEmpty(values);
  }
}
