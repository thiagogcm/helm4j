package dev.nthings.helm4j.runtime.ffm.internal;

import java.util.Map;

import dev.nthings.helm4j.spi.SystemGateway;
import dev.nthings.helm4j.system.VersionInfo;

/** Reports the versions of the native library. */
record NativeSystemGateway(HelmCalls calls) implements SystemGateway {

  @Override
  public VersionInfo version() {
    var response = calls.call("version", Map.of(), VersionPayload.class);
    return new VersionInfo(response.version(), response.goVersion(), response.helmVersion());
  }

  private record VersionPayload(String version, String goVersion, String helmVersion) {}
}
