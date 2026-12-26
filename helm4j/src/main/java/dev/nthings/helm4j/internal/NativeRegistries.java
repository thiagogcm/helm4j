package dev.nthings.helm4j.internal;

import java.util.Objects;

import dev.nthings.helm4j.repository.Registries;
import dev.nthings.helm4j.repository.RegistryLogin;
import dev.nthings.helm4j.repository.RegistryLogout;
import dev.nthings.helm4j.repository.RegistryResult;

/** Logs in to and out of OCI registries. */
record NativeRegistries(HelmCalls calls) implements Registries {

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
