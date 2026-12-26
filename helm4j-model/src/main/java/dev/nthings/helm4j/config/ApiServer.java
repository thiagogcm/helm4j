package dev.nthings.helm4j.config;

import java.net.URI;

import dev.nthings.helm4j.internal.model.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * Connection to an API server with a bearer token, such as the one of a service account. Requests
 * without a namespace use {@code default}. Use a kubeconfig for every other kind of credentials.
 *
 * @param url the {@code https://} address of the API server
 * @param token the bearer token; create another client when it changes
 * @param certificateAuthority the PEM certificates to verify the server with, or {@code null} for
 *     the ones of the system
 */
public record ApiServer(String url, String token, @Nullable String certificateAuthority)
    implements ClusterConnection {

  public ApiServer {
    url = ModelSupport.requireNonBlank(url, "url");
    // The Kubernetes client sends no token over a connection without TLS.
    if (!"https".equalsIgnoreCase(URI.create(url).getScheme())) {
      throw new IllegalArgumentException("API server URL must start with 'https://'");
    }
    token = ModelSupport.requireNonBlank(token, "token");
    certificateAuthority = ModelSupport.normalizeBlankToNull(certificateAuthority);
  }

  /** Leaves out the token. */
  @Override
  public String toString() {
    return "ApiServer[url=" + url + "]";
  }
}
