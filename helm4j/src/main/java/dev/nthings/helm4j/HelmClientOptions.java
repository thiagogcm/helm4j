package dev.nthings.helm4j;

import java.util.Objects;

import org.jspecify.annotations.Nullable;

/**
 * The settings of a client, for {@link HelmClient#create(java.util.function.Consumer)}.
 *
 * <p>Clients for different clusters can work side by side. An option that is not set keeps the
 * choice that the Helm CLI would make from the environment variables and the files of the user.
 */
public final class HelmClientOptions {

  @Nullable ClusterConnection cluster;
  @Nullable ReleaseStorage storage;
  HelmFiles files = HelmFiles.defaults();

  HelmClientOptions() {}

  /** Sets the cluster that every operation of the client works with. */
  public HelmClientOptions cluster(ClusterConnection value) {
    cluster = Objects.requireNonNull(value, "cluster");
    return this;
  }

  /** Sets where Helm keeps the releases. */
  public HelmClientOptions storage(ReleaseStorage value) {
    storage = Objects.requireNonNull(value, "storage");
    return this;
  }

  /** Sets the repository and registry files of Helm. */
  public HelmClientOptions files(HelmFiles value) {
    files = Objects.requireNonNull(value, "files");
    return this;
  }
}
