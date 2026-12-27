package dev.nthings.helm4j.chart;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Charts#searchRepositories}. */
public final class RepositorySearchOptions {

  private boolean regularExpression;
  private boolean allVersions;
  private boolean includePreReleases;
  private @Nullable String version;

  /** Treats the keyword as a regular expression. */
  public RepositorySearchOptions regularExpression() {
    regularExpression = true;
    return this;
  }

  /** Returns every version of a chart instead of the latest one. */
  public RepositorySearchOptions allVersions() {
    allVersions = true;
    return this;
  }

  /** Finds pre-releases too. It has no effect with {@link #version}. */
  public RepositorySearchOptions includePreReleases() {
    includePreReleases = true;
    return this;
  }

  /** Finds only versions in a range, such as {@code ^1.4.0}. */
  public RepositorySearchOptions version(String version) {
    this.version = ModelSupport.requireNonBlank(version, "version");
    return this;
  }
}
