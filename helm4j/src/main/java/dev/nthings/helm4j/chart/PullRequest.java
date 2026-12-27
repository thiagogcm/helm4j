package dev.nthings.helm4j.chart;

import java.nio.file.Path;
import java.util.Objects;

import org.jspecify.annotations.Nullable;

/** Request parameters for pulling a chart archive. */
public record PullRequest(
    Chart chart,
    boolean untar,
    @Nullable Path untarDirectory,
    @Nullable Path destinationDirectory) {

  public PullRequest {
    chart = Objects.requireNonNull(chart, "chart");
    untarDirectory = absoluteOrNull(untarDirectory);
    destinationDirectory = absoluteOrNull(destinationDirectory);
  }

  public static Builder builder() {
    return new Builder();
  }

  public static final class Builder {
    private @Nullable Chart chart;
    private boolean untar;
    private @Nullable Path untarDirectory;
    private @Nullable Path destinationDirectory;

    private Builder() {}

    public Builder chart(Chart value) {
      this.chart = value;
      return this;
    }

    public Builder untar(boolean value) {
      this.untar = value;
      return this;
    }

    public Builder untarDirectory(Path value) {
      this.untarDirectory = value;
      return this;
    }

    public Builder destinationDirectory(Path value) {
      this.destinationDirectory = value;
      return this;
    }

    public PullRequest build() {
      return new PullRequest(
          Objects.requireNonNull(chart, "chart"), untar, untarDirectory, destinationDirectory);
    }
  }

  private static @Nullable Path absoluteOrNull(@Nullable Path value) {
    if (value == null) {
      return null;
    }
    return value.toAbsolutePath();
  }
}
