package dev.nthings.helm4j.repository;

import java.util.function.Consumer;

import dev.nthings.helm4j.Credentials;
import dev.nthings.helm4j.HelmException;
import dev.nthings.helm4j.TlsOptions;

/**
 * The logins to OCI registries that Helm keeps.
 *
 * <p>Every operation throws {@link HelmException} if it fails.
 */
public interface Registries {

  /** Checks credentials for a registry and saves them. */
  default void login(String host, Credentials credentials) {
    login(host, credentials, tls -> {});
  }

  /**
   * Checks credentials for a registry and saves them.
   *
   * @param host the registry, such as {@code registry.example.com:5000}
   */
  void login(String host, Credentials credentials, Consumer<? super TlsOptions> tls);

  /** Deletes the credentials for a registry. */
  void logout(String host);
}
