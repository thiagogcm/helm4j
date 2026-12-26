package dev.nthings.helm4j.config;

import java.nio.file.Path;
import java.util.Objects;

/**
 * The Kubernetes cluster that a client works with, and the credentials for it.
 *
 * <p>A connection is complete: Helm ignores the {@code HELM_NAMESPACE} environment variable and
 * every {@code HELM_KUBE*} one. A client without a connection finds the cluster like the Helm CLI,
 * which includes the service account of the pod it runs in.
 *
 * <p>A kubeconfig can name files to read and commands to run for its credentials. Accept one only
 * from a source that you trust, or use {@link #apiServer}.
 */
public sealed interface ClusterConnection permits KubeconfigFile, KubeconfigContent, ApiServer {

  /**
   * A context of the kubeconfig in the standard location: the files in the {@code KUBECONFIG}
   * environment variable, or {@code ~/.kube/config}.
   */
  static KubeconfigFile context(String context) {
    return new KubeconfigFile(null, Objects.requireNonNull(context, "context"));
  }

  /** The current context of a kubeconfig file. */
  static KubeconfigFile kubeconfig(Path file) {
    return new KubeconfigFile(Objects.requireNonNull(file, "file"), null);
  }

  /** A context of a kubeconfig file. */
  static KubeconfigFile kubeconfig(Path file, String context) {
    return new KubeconfigFile(
        Objects.requireNonNull(file, "file"), Objects.requireNonNull(context, "context"));
  }

  /** The current context of a kubeconfig in memory, such as one from a secret store. */
  static KubeconfigContent kubeconfigContent(String yaml) {
    return new KubeconfigContent(yaml, null);
  }

  /** A context of a kubeconfig in memory. */
  static KubeconfigContent kubeconfigContent(String yaml, String context) {
    return new KubeconfigContent(yaml, Objects.requireNonNull(context, "context"));
  }

  /** An API server whose certificate the system trusts. */
  static ApiServer apiServer(String url, String token) {
    return new ApiServer(url, token, null);
  }

  /** An API server with its own certificate authority, which most clusters have. */
  static ApiServer apiServer(String url, String token, String certificateAuthority) {
    return new ApiServer(url, token, certificateAuthority);
  }
}
