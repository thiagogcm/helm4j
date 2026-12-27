package dev.nthings.helm4j.internal;

import java.nio.file.Path;
import java.time.Duration;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Objects;

import org.jspecify.annotations.Nullable;

/** Shared value normalization and immutable copy helpers for SDK records. */
public final class ModelSupport {

  private ModelSupport() {}

  public static @Nullable String normalizeBlankToNull(@Nullable String value) {
    if (value == null || value.isBlank()) {
      return null;
    }
    return value.strip();
  }

  /** Makes a path independent of the working directory. */
  public static @Nullable Path normalizePath(@Nullable Path value) {
    return value == null ? null : value.toAbsolutePath().normalize();
  }

  /** Validates a required non-blank string and returns it stripped of surrounding whitespace. */
  public static String requireNonBlank(@Nullable String value, String field) {
    Objects.requireNonNull(value, field);
    var stripped = value.strip();
    if (stripped.isEmpty()) {
      throw new IllegalArgumentException(field + " must not be blank");
    }
    return stripped;
  }

  /** Makes a required path independent of the working directory. */
  public static Path absolute(Path value, String field) {
    return Objects.requireNonNull(value, field).toAbsolutePath().normalize();
  }

  public static Duration requirePositive(Duration value, String field) {
    if (!value.isPositive()) {
      throw new IllegalArgumentException(field + " must be positive");
    }
    return value;
  }

  public static int requirePositive(int value, String field) {
    if (value <= 0) {
      throw new IllegalArgumentException(field + " must be positive");
    }
    return value;
  }

  public static <T> List<T> immutableListOrEmpty(@Nullable List<T> value) {
    if (value == null || value.isEmpty()) {
      return List.of();
    }
    return List.copyOf(value);
  }

  /**
   * Copies chart values. Unlike {@link Map#copyOf}, this keeps {@code null}, which Helm uses to
   * remove a default value of the chart.
   */
  public static Map<String, @Nullable Object> immutableValues(
      Map<String, ? extends @Nullable Object> value) {
    return Collections.unmodifiableMap(new LinkedHashMap<>(value));
  }

  public static Map<String, @Nullable Object> immutableValuesOrEmpty(
      @Nullable Map<String, @Nullable Object> value) {
    return value == null ? Map.of() : immutableValues(value);
  }

  /** Strips the names and drops the blank and repeated ones. */
  public static List<String> normalizeNames(@Nullable List<String> value) {
    if (value == null) {
      return List.of();
    }
    return value.stream()
        .filter(name -> name != null && !name.isBlank())
        .map(String::strip)
        .distinct()
        .toList();
  }

  public static <T> Map<String, T> immutableMapOrEmpty(@Nullable Map<String, T> value) {
    if (value == null || value.isEmpty()) {
      return Map.of();
    }
    return Map.copyOf(value);
  }
}
