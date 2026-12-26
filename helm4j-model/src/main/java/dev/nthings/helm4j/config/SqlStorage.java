package dev.nthings.helm4j.config;

import dev.nthings.helm4j.internal.model.ModelSupport;

/**
 * Release storage in a PostgreSQL database. Helm creates its tables on first use.
 *
 * <p>The process keeps a connection pool for each connection string and namespace, which closing
 * the client does not end.
 *
 * @param connectionString a URL or the {@code key=value} form of PostgreSQL
 */
public record SqlStorage(String connectionString) implements ReleaseStorage {

  public SqlStorage {
    connectionString = ModelSupport.requireNonBlank(connectionString, "connectionString");
  }

  /** Leaves out the connection string, which holds the password. */
  @Override
  public String toString() {
    return "SqlStorage[]";
  }
}
