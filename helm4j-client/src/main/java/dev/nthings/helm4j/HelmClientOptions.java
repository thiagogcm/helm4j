package dev.nthings.helm4j;

import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Objects;

import dev.nthings.helm4j.config.ClusterConnection;
import dev.nthings.helm4j.config.HelmFiles;
import dev.nthings.helm4j.config.ReleaseStorage;
import dev.nthings.helm4j.spi.HelmEngineConfig;

import org.jspecify.annotations.Nullable;

/**
 * Options for {@link HelmClient#create(HelmClientOptions)}.
 *
 * <p>Each client has its own settings, so clients for different clusters can work side by side. An
 * option that is not set keeps the choice that the Helm CLI would make from the environment
 * variables and the files of the user.
 */
public final class HelmClientOptions {

  private final @Nullable String runtimeId;
  private final @Nullable ClusterConnection cluster;
  private final @Nullable ReleaseStorage storage;
  private final HelmFiles files;
  private final Map<String, String> properties;

  private HelmClientOptions(Builder builder) {
    this.runtimeId = builder.runtimeId;
    this.cluster = builder.cluster;
    this.storage = builder.storage;
    this.files = builder.files;
    this.properties = Map.copyOf(builder.properties);
  }

  public static Builder builder() {
    return new Builder();
  }

  public @Nullable String runtimeId() {
    return runtimeId;
  }

  public @Nullable ClusterConnection cluster() {
    return cluster;
  }

  public @Nullable ReleaseStorage storage() {
    return storage;
  }

  public HelmFiles files() {
    return files;
  }

  public Map<String, String> properties() {
    return properties;
  }

  /** Internal: build the {@link HelmEngineConfig} a provider sees. */
  HelmEngineConfig toEngineConfig() {
    return new HelmEngineConfig(cluster, storage, files, properties);
  }

  public static final class Builder {
    private @Nullable String runtimeId;
    private @Nullable ClusterConnection cluster;
    private @Nullable ReleaseStorage storage;
    private HelmFiles files = HelmFiles.defaults();
    private final Map<String, String> properties = new LinkedHashMap<>();

    private Builder() {}

    /** Selects the runtime provider, which matters when more than one is on the module path. */
    public Builder runtime(String id) {
      this.runtimeId = id;
      return this;
    }

    /** Sets the cluster that every operation of the client works with. */
    public Builder cluster(ClusterConnection value) {
      this.cluster = value;
      return this;
    }

    /** Sets where Helm keeps the releases. */
    public Builder storage(ReleaseStorage value) {
      this.storage = value;
      return this;
    }

    /** Sets the repository and registry files of Helm. */
    public Builder files(HelmFiles value) {
      this.files = Objects.requireNonNull(value, "files");
      return this;
    }

    /** Adds a setting that only one specific runtime understands. */
    public Builder property(String key, String value) {
      this.properties.put(
          Objects.requireNonNull(key, "key"), Objects.requireNonNull(value, "value"));
      return this;
    }

    public HelmClientOptions build() {
      return new HelmClientOptions(this);
    }
  }
}
