package dev.nthings.helm4j.spi;

import java.util.Map;
import java.util.Objects;
import java.util.Optional;

import dev.nthings.helm4j.config.ClusterConnection;
import dev.nthings.helm4j.config.HelmFiles;
import dev.nthings.helm4j.config.ReleaseStorage;

import org.jspecify.annotations.Nullable;

/**
 * Configuration handed to {@link HelmEngineProvider#create(HelmEngineConfig)}.
 *
 * <p>Providers must reject a typed setting that they cannot honor, because it decides which cluster
 * and which releases an operation changes. They ignore the {@link #properties()} that they do not
 * know.
 *
 * @param cluster the cluster to work with, or {@code null} to find it like the Helm CLI
 * @param storage where to keep releases, or {@code null} to choose it like the Helm CLI
 * @param files the files that Helm keeps between operations
 * @param properties settings of one specific runtime
 */
public record HelmEngineConfig(
    @Nullable ClusterConnection cluster,
    @Nullable ReleaseStorage storage,
    HelmFiles files,
    Map<String, String> properties) {

  public HelmEngineConfig {
    Objects.requireNonNull(files, "files");
    properties = Map.copyOf(Objects.requireNonNull(properties, "properties"));
  }

  public static HelmEngineConfig empty() {
    return new HelmEngineConfig(null, null, HelmFiles.defaults(), Map.of());
  }

  public Optional<String> property(String key) {
    return Optional.ofNullable(properties.get(Objects.requireNonNull(key, "key")));
  }
}
