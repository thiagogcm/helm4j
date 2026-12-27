package dev.nthings.helm4j.repository;

import java.util.List;
import java.util.function.Consumer;

import dev.nthings.helm4j.HelmException;

/**
 * The chart repositories that Helm knows by name.
 *
 * <pre>{@code
 * helm.repositories().add("bitnami", "https://charts.bitnami.com/bitnami");
 * helm.releases("apps").install("web", Chart.repository("bitnami/nginx"));
 * }</pre>
 *
 * <p>Every operation throws {@link HelmException} if it fails.
 */
public interface Repositories {

  /** Saves a repository under a name and downloads its index. */
  default void add(String name, String url) {
    add(name, url, options -> {});
  }

  /** Saves a repository under a name and downloads its index. */
  void add(String name, String url, Consumer<? super AddRepositoryOptions> options);

  /** Returns the repositories. */
  List<Repository> list();

  /**
   * Downloads the current index of repositories.
   *
   * @param names the repositories to update, or nothing for all of them
   * @return the outcome for each repository. A failed download is a result, not an exception.
   */
  List<RepositoryUpdate> update(String... names);

  /**
   * Forgets repositories.
   *
   * @param names at least one repository. If one of them does not exist, nothing changes.
   */
  void remove(String... names);
}
