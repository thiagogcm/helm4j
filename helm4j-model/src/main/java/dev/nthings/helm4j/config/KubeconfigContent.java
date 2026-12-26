package dev.nthings.helm4j.config;

import dev.nthings.helm4j.internal.model.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * Connection from a kubeconfig in memory. Its content never reaches the disk.
 *
 * @param yaml the kubeconfig; paths in it must be absolute
 * @param context the context to use, or {@code null} for the current one
 */
public record KubeconfigContent(String yaml, @Nullable String context)
    implements ClusterConnection {

  public KubeconfigContent {
    yaml = ModelSupport.requireNonBlank(yaml, "yaml");
    // A blank name must not select the current context, which may be another cluster.
    context = context == null ? null : ModelSupport.requireNonBlank(context, "context");
  }

  /** Leaves out the content, which holds credentials. */
  @Override
  public String toString() {
    return "KubeconfigContent[context=" + context + "]";
  }
}
