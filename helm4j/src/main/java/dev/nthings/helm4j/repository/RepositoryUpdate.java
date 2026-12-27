package dev.nthings.helm4j.repository;

import org.jspecify.annotations.Nullable;

/**
 * The outcome of an update for one repository.
 *
 * @param failure why the download failed, or {@code null} if it succeeded
 */
public record RepositoryUpdate(String name, @Nullable String failure) {

  public boolean succeeded() {
    return failure == null;
  }
}
