package dev.nthings.helm4j.internal;

import java.nio.file.Path;
import java.util.LinkedHashMap;
import java.util.Map;

import dev.nthings.helm4j.ApiServer;
import dev.nthings.helm4j.ClusterConnection;
import dev.nthings.helm4j.HelmFiles;
import dev.nthings.helm4j.KubeconfigContent;
import dev.nthings.helm4j.KubeconfigFile;
import dev.nthings.helm4j.KubernetesStorage;
import dev.nthings.helm4j.ReleaseStorage;
import dev.nthings.helm4j.SqlStorage;

import org.jspecify.annotations.Nullable;

/** Converts the settings of a client to the form that the native library reads. */
final class ClientSettings {

  private ClientSettings() {}

  static Map<String, Object> of(
      @Nullable ClusterConnection cluster, @Nullable ReleaseStorage storage, HelmFiles files) {
    var options = options();
    if (cluster != null) {
      options.put("cluster", cluster(cluster));
    }
    if (storage != null) {
      options.put("storage", storage(storage));
    }
    options.put("files", files(files));
    return options;
  }

  private static Map<String, Object> cluster(ClusterConnection connection) {
    var options = options();
    switch (connection) {
      case KubeconfigFile(var file, var context) -> {
        putPath(options, "kubeconfig", file);
        putIfNonNull(options, "context", context);
      }
      case KubeconfigContent(var yaml, var context) -> {
        options.put("kubeconfigContent", yaml);
        putIfNonNull(options, "context", context);
      }
      case ApiServer(var url, var token, var certificateAuthority) -> {
        options.put("server", url);
        options.put("token", token);
        putIfNonNull(options, "certificateAuthority", certificateAuthority);
      }
    }
    return options;
  }

  private static Map<String, Object> storage(ReleaseStorage storage) {
    return switch (storage) {
      case KubernetesStorage.SECRETS -> Map.of("driver", "secret");
      case KubernetesStorage.CONFIG_MAPS -> Map.of("driver", "configmap");
      case SqlStorage(var connectionString) ->
          Map.of("driver", "sql", "sqlConnection", connectionString);
    };
  }

  private static Map<String, Object> files(HelmFiles files) {
    var options = options();
    putPath(options, "repositoryConfig", files.repositoryConfig());
    putPath(options, "repositoryCache", files.repositoryCache());
    putPath(options, "registryConfig", files.registryConfig());
    putPath(options, "contentCache", files.contentCache());
    return options;
  }

  private static LinkedHashMap<String, Object> options() {
    return new LinkedHashMap<>();
  }

  private static void putIfNonNull(Map<String, Object> target, String key, @Nullable Object value) {
    if (value != null) {
      target.put(key, value);
    }
  }

  private static void putPath(Map<String, Object> target, String key, @Nullable Path value) {
    if (value != null) {
      target.put(key, value.toString());
    }
  }
}
