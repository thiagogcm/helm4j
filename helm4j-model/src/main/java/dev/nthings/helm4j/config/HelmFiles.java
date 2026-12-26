package dev.nthings.helm4j.config;

import java.nio.file.Path;

import dev.nthings.helm4j.internal.model.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * The files that Helm keeps between operations. Clients with the same files share their
 * repositories and registry logins. {@code null} keeps the file of the Helm CLI.
 *
 * @param repositoryConfig the file with the names and URLs of the repositories
 * @param repositoryCache the directory for the indexes of the repositories
 * @param registryConfig the file with the credentials of registry logins; for a registry that it
 *     does not name, Helm looks in the configuration of Docker
 * @param contentCache the directory for downloaded charts
 */
public record HelmFiles(
    @Nullable Path repositoryConfig,
    @Nullable Path repositoryCache,
    @Nullable Path registryConfig,
    @Nullable Path contentCache) {

  private static final HelmFiles DEFAULTS = new HelmFiles(null, null, null, null);

  public HelmFiles {
    repositoryConfig = ModelSupport.normalizePath(repositoryConfig);
    repositoryCache = ModelSupport.normalizePath(repositoryCache);
    registryConfig = ModelSupport.normalizePath(registryConfig);
    contentCache = ModelSupport.normalizePath(contentCache);
  }

  /** The files of the Helm CLI. */
  public static HelmFiles defaults() {
    return DEFAULTS;
  }

  /** Every file below one directory, which keeps the client apart from the Helm CLI. */
  public static HelmFiles in(Path directory) {
    return new HelmFiles(
        directory.resolve("repositories.yaml"),
        directory.resolve("cache", "repository"),
        directory.resolve("registry", "config.json"),
        directory.resolve("cache", "content"));
  }

  public static Builder builder() {
    return new Builder();
  }

  public static final class Builder {
    private @Nullable Path repositoryConfig;
    private @Nullable Path repositoryCache;
    private @Nullable Path registryConfig;
    private @Nullable Path contentCache;

    private Builder() {}

    public Builder repositoryConfig(Path value) {
      this.repositoryConfig = value;
      return this;
    }

    public Builder repositoryCache(Path value) {
      this.repositoryCache = value;
      return this;
    }

    public Builder registryConfig(Path value) {
      this.registryConfig = value;
      return this;
    }

    public Builder contentCache(Path value) {
      this.contentCache = value;
      return this;
    }

    public HelmFiles build() {
      return new HelmFiles(repositoryConfig, repositoryCache, registryConfig, contentCache);
    }
  }
}
