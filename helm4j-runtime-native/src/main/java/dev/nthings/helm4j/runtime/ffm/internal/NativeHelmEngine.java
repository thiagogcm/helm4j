package dev.nthings.helm4j.runtime.ffm.internal;

import dev.nthings.helm4j.spi.ChartGateway;
import dev.nthings.helm4j.spi.HelmEngine;
import dev.nthings.helm4j.spi.HelmEngineConfig;
import dev.nthings.helm4j.spi.RegistryGateway;
import dev.nthings.helm4j.spi.ReleaseGateway;
import dev.nthings.helm4j.spi.RepositoryGateway;
import dev.nthings.helm4j.spi.SystemGateway;

/** The {@link HelmEngine} that runs Helm inside this process. */
public record NativeHelmEngine(
    ReleaseGateway releases,
    ChartGateway charts,
    RepositoryGateway repositories,
    RegistryGateway registries,
    SystemGateway system)
    implements HelmEngine {

  private NativeHelmEngine(HelmCalls calls) {
    this(
        new NativeReleaseGateway(calls),
        new NativeChartGateway(calls),
        new NativeRepositoryGateway(calls),
        new NativeRegistryGateway(calls),
        new NativeSystemGateway(calls));
  }

  public NativeHelmEngine(HelmEngineConfig config) {
    this(new HelmCalls(NativeLibrary.get(), NativeOptions.client(config)));
  }
}
