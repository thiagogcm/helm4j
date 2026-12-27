package dev.nthings.helm4j.internal;

import java.nio.file.Path;
import java.time.Duration;
import java.util.Collections;
import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Objects;
import java.util.function.Consumer;

import org.jspecify.annotations.Nullable;

/** Checks and copies the arguments of the public API. */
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

  /**
   * Copies chart values. Unlike {@link Map#copyOf}, this keeps {@code null}, which Helm uses to
   * remove a default value of the chart.
   */
  public static Map<String, @Nullable Object> immutableValues(
      Map<String, ? extends @Nullable Object> value) {
    return Collections.unmodifiableMap(new LinkedHashMap<>(value));
  }

  /** Lets the caller of an operation change its options. */
  public static <T> T configure(T options, Consumer<? super T> configure) {
    configure.accept(options);
    return options;
  }

  /** Validates the address of an OCI registry or of a chart in it. */
  public static String requireOci(String value, String field) {
    var checked = requireNonBlank(value, field);
    if (!checked.startsWith("oci://")) {
      throw new IllegalArgumentException(field + " must start with 'oci://'");
    }
    return checked;
  }
}
