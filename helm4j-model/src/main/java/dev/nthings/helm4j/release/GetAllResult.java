package dev.nthings.helm4j.release;

import java.util.List;
import java.util.Map;

import dev.nthings.helm4j.internal.model.ModelSupport;

import org.jspecify.annotations.Nullable;

/** Result of `helm get all`. */
public record GetAllResult(
    Release release,
    Map<String, @Nullable Object> values,
    String manifest,
    List<HookInfo> hooks,
    String notes) {

  public GetAllResult {
    values = ModelSupport.immutableValuesOrEmpty(values);
    hooks = ModelSupport.immutableListOrEmpty(hooks);
  }
}
