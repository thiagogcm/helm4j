package dev.nthings.helm4j.internal;

import java.nio.file.Path;
import java.time.Duration;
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
import dev.nthings.helm4j.chart.Chart;
import dev.nthings.helm4j.chart.DependencyRequest;
import dev.nthings.helm4j.chart.LintRequest;
import dev.nthings.helm4j.chart.PackageChartRequest;
import dev.nthings.helm4j.chart.PullRequest;
import dev.nthings.helm4j.chart.PushRequest;
import dev.nthings.helm4j.chart.SearchCharts;
import dev.nthings.helm4j.chart.SearchHub;
import dev.nthings.helm4j.chart.ShowMode;
import dev.nthings.helm4j.chart.ShowRequest;
import dev.nthings.helm4j.chart.TemplateRequest;
import dev.nthings.helm4j.repository.AddRepository;
import dev.nthings.helm4j.repository.RegistryLogin;
import dev.nthings.helm4j.repository.RegistryLogout;
import dev.nthings.helm4j.repository.RemoveRepository;
import dev.nthings.helm4j.repository.UpdateRepositories;

import org.jspecify.annotations.Nullable;

/** Converts requests to the options of the native operations. */
final class NativeOptions {

  private NativeOptions() {}

  /** The settings of a client, which every operation accepts next to its own options. */
  static Map<String, Object> client(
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

  static Map<String, Object> repoAdd(AddRepository request) {
    var options = options();
    putIfNonNull(options, "name", request.name());
    putIfNonNull(options, "url", request.url());
    putIfNonNull(options, "credentials", request.credentials());
    options.put("tls", request.tls());
    options.put("passCredentialsToAllHosts", request.passCredentialsToAllHosts());
    options.put("forceUpdate", request.forceUpdate());
    options.put("allowDeprecatedRepos", request.allowDeprecatedRepositories());
    putIfNonNull(options, "timeout", durationString(request.timeout()));
    return options;
  }

  static Map<String, Object> repoUpdate(UpdateRepositories request) {
    var options = options();
    options.put("names", request.names());
    putIfNonNull(options, "timeout", durationString(request.timeout()));
    return options;
  }

  static Map<String, Object> repoRemove(RemoveRepository request) {
    var options = options();
    options.put("names", request.names());
    return options;
  }

  static Map<String, Object> searchRepo(SearchCharts request) {
    var options = options();
    putIfNonNull(options, "keyword", request.keyword());
    options.put("regexp", request.regularExpression());
    options.put("versions", request.includeAllVersions());
    options.put("devel", request.includePreReleaseVersions());
    putIfNonNull(options, "version", request.versionConstraint());
    options.put("failOnNoResult", request.failIfNoResults());
    options.put("maxColWidth", request.maxColumnWidth());
    return options;
  }

  static Map<String, Object> searchHub(SearchHub request) {
    var options = options();
    putIfNonNull(options, "keyword", request.keyword());
    putIfNonNull(options, "endpoint", request.endpoint());
    options.put("failOnNoResult", request.failIfNoResults());
    options.put("listRepoUrl", request.listRepositoryUrl());
    options.put("maxColWidth", request.maxColumnWidth());
    return options;
  }

  static Map<String, Object> show(ShowMode mode, Chart chart, ShowRequest request) {
    var options = options();
    options.put("mode", mode.wireValue());
    options.put("chart", chart);
    putIfNonNull(options, "jsonpath", request.valuesJsonPath());
    return options;
  }

  static Map<String, Object> template(TemplateRequest request) {
    var options = options();
    putIfNonNull(options, "name", request.releaseName());
    options.put("chart", request.chart());

    putIfNonNull(options, "namespace", request.namespace());
    putIfNonNull(options, "description", request.description());
    options.put("skipCrds", request.skipCrds());
    options.put("disableHooks", request.disableHooks());
    options.put("disableOpenApiValidation", request.disableOpenApiValidation());
    options.put("generateName", request.generateName());
    putIfNonNull(options, "nameTemplate", request.nameTemplate());
    options.put("subNotes", request.subNotes());
    options.put("enableDns", request.enableDns());
    options.put("includeCrds", request.includeCrds());
    options.put("dependencyUpdate", request.dependencyUpdate());

    if (!request.apiVersions().isEmpty()) {
      options.put("apiVersions", request.apiVersions());
    }
    putIfNonNull(options, "values", request.values());
    if (!request.labels().isEmpty()) {
      options.put("labels", request.labels());
    }

    return options;
  }

  static Map<String, Object> lint(LintRequest request) {
    var options = options();
    putPath(options, "path", request.chartPath());
    options.put("strict", request.strict());
    options.put("quiet", request.quiet());
    options.put("withSubcharts", request.withSubcharts());
    if (!request.values().isEmpty()) {
      options.put("values", request.values());
    }
    return options;
  }

  static Map<String, Object> pull(PullRequest request) {
    var options = options();
    options.put("chart", request.chart());

    options.put("untar", request.untar());
    putPath(options, "untarDir", request.untarDirectory());
    putPath(options, "destDir", request.destinationDirectory());

    return options;
  }

  static Map<String, Object> push(PushRequest request) {
    var options = options();
    putIfNonNull(options, "chart", request.chartReference());
    putIfNonNull(options, "remote", request.remote());
    options.put("tls", request.tls());
    return options;
  }

  static Map<String, Object> packageChart(PackageChartRequest request) {
    var options = options();
    putPath(options, "path", request.chartPath());
    putIfNonNull(options, "version", request.version());
    putIfNonNull(options, "appVersion", request.appVersion());
    putPath(options, "destination", request.destination());
    options.put("dependencyUpdate", request.dependencyUpdate());
    options.put("sign", request.sign());
    putIfNonNull(options, "key", request.key());
    putIfNonNull(options, "keyring", request.keyring());
    putIfNonNull(options, "passphraseFile", request.passphraseFile());
    options.put("tls", request.tls());
    return options;
  }

  static Map<String, Object> dependency(DependencyRequest request) {
    var options = options();
    putPath(options, "path", request.chartPath());
    options.put("skipRefresh", request.skipRefresh());
    options.put("verify", request.verify());
    putIfNonNull(options, "keyring", request.keyring());
    options.put("tls", request.tls());
    return options;
  }

  static Map<String, Object> registryLogin(RegistryLogin request) {
    var options = options();
    putIfNonNull(options, "hostname", request.hostname());
    putIfNonNull(options, "credentials", request.credentials());
    options.put("tls", request.tls());
    return options;
  }

  static Map<String, Object> registryLogout(RegistryLogout request) {
    var options = options();
    putIfNonNull(options, "hostname", request.hostname());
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

  private static @Nullable String durationString(@Nullable Duration value) {
    if (value == null) {
      return null;
    }
    return value.toMillis() + "ms";
  }
}
