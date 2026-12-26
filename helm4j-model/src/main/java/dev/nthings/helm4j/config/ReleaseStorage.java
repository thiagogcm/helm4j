package dev.nthings.helm4j.config;

/**
 * Where Helm keeps the history of the releases. Helm finds a release only in the storage that it
 * was installed with.
 */
public sealed interface ReleaseStorage permits KubernetesStorage, SqlStorage {

  /** Secrets in the namespace of the release, the default of Helm. */
  static KubernetesStorage secrets() {
    return KubernetesStorage.SECRETS;
  }

  /** ConfigMaps in the namespace of the release. */
  static KubernetesStorage configMaps() {
    return KubernetesStorage.CONFIG_MAPS;
  }

  /**
   * A PostgreSQL database.
   *
   * @param connectionString for example {@code postgresql://user:password@host:5432/helm}
   */
  static SqlStorage sql(String connectionString) {
    return new SqlStorage(connectionString);
  }
}
