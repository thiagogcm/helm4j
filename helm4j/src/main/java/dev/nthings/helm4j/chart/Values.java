package dev.nthings.helm4j.chart;

import java.nio.file.Path;
import java.util.List;
import java.util.Map;
import java.util.Objects;
import java.util.stream.Stream;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * Values for a chart from maps, YAML text, and files.
 *
 * <pre>{@code
 * Values.file(Path.of("values.yaml")).and(Map.of("replicaCount", 3));
 * }</pre>
 *
 * <p>Helm merges the sources. A later one wins over an earlier one, and all of them win over the
 * defaults of the chart. {@code null} removes a value.
 */
public final class Values {

  private final List<Source> sources;

  private Values(List<Source> sources) {
    this.sources = sources;
  }

  /** Values from maps, lists, strings, numbers, booleans, and {@code null}. */
  public static Values of(Map<String, ? extends @Nullable Object> values) {
    return new Values(List.of(new Source(ModelSupport.immutableValues(values), null, null)));
  }

  /** Values from YAML text. */
  public static Values yaml(String yaml) {
    return new Values(List.of(new Source(null, Objects.requireNonNull(yaml, "yaml"), null)));
  }

  /** Values from a YAML file, which Helm reads when the operation runs. */
  public static Values file(Path file) {
    return new Values(List.of(new Source(null, null, ModelSupport.absolute(file, "file"))));
  }

  /** Adds values that win over these. */
  public Values and(Values later) {
    return new Values(Stream.concat(sources.stream(), later.sources.stream()).toList());
  }

  /** Adds values that win over these. */
  public Values and(Map<String, ? extends @Nullable Object> later) {
    return and(of(later));
  }

  private record Source(
      @Nullable Map<String, @Nullable Object> map, @Nullable String yaml, @Nullable Path file) {}
}
