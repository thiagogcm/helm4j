package dev.nthings.helm4j.internal;

import java.util.Map;

import dev.nthings.helm4j.ClusterConnection;
import dev.nthings.helm4j.HelmClient;
import dev.nthings.helm4j.HelmFiles;
import dev.nthings.helm4j.ReleaseStorage;
import dev.nthings.helm4j.VersionInfo;
import dev.nthings.helm4j.chart.Charts;
import dev.nthings.helm4j.release.Releases;
import dev.nthings.helm4j.repository.Registries;
import dev.nthings.helm4j.repository.Repositories;

import org.jspecify.annotations.Nullable;

/** The client that runs Helm inside this process. */
public final class NativeHelmClient implements HelmClient {

  private final HelmCalls calls;

  public NativeHelmClient(
      @Nullable ClusterConnection cluster, @Nullable ReleaseStorage storage, HelmFiles files) {
    calls = new HelmCalls(NativeLibrary.get(), NativeOptions.client(cluster, storage, files));
  }

  @Override
  public Releases releases() {
    return new NativeReleases(calls);
  }

  @Override
  public Charts charts() {
    return new NativeCharts(calls);
  }

  @Override
  public Repositories repositories() {
    return new NativeRepositories(calls);
  }

  @Override
  public Registries registries() {
    return new NativeRegistries(calls);
  }

  @Override
  public VersionInfo version() {
    var response = calls.call("version", Map.of(), VersionPayload.class);
    return new VersionInfo(response.version(), response.goVersion(), response.helmVersion());
  }

  private record VersionPayload(String version, String goVersion, String helmVersion) {}
}
