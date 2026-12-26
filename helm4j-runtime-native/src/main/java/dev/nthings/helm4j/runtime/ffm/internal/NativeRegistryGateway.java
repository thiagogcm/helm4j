package dev.nthings.helm4j.runtime.ffm.internal;

import java.util.Objects;

import dev.nthings.helm4j.registry.RegistryLogin;
import dev.nthings.helm4j.registry.RegistryLogout;
import dev.nthings.helm4j.registry.RegistryResult;
import dev.nthings.helm4j.spi.RegistryGateway;

/** Logs in to and out of OCI registries. */
record NativeRegistryGateway(HelmCalls calls) implements RegistryGateway {

  @Override
  public RegistryResult login(RegistryLogin request) {
    var hostname = Objects.requireNonNull(request.hostname(), "hostname");
    calls.call("registry.login", NativeOptions.registryLogin(request), Void.class);
    return new RegistryResult(hostname, "ok");
  }

  @Override
  public RegistryResult logout(RegistryLogout request) {
    var hostname = Objects.requireNonNull(request.hostname(), "hostname");
    calls.call("registry.logout", NativeOptions.registryLogout(request), Void.class);
    return new RegistryResult(hostname, "ok");
  }
}
