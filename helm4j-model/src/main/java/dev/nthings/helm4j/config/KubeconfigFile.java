package dev.nthings.helm4j.config;

import java.nio.file.Path;

import dev.nthings.helm4j.internal.model.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * Connection from a kubeconfig on disk. Helm reads the file again for each operation.
 *
 * @param file the kubeconfig, or {@code null} for the one in the standard location
 * @param context the context to use, or {@code null} for the current one
 */
public record KubeconfigFile(@Nullable Path file, @Nullable String context)
    implements ClusterConnection {

  public KubeconfigFile {
    file = ModelSupport.normalizePath(file);
    // A blank name must not select the current context, which may be another cluster.
    context = context == null ? null : ModelSupport.requireNonBlank(context, "context");
  }
}
