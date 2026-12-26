package dev.nthings.helm4j.repository;

import java.util.function.Consumer;

/** OCI registry namespace: login/logout against an OCI registry. */
public interface Registries {

  default RegistryResult login(Consumer<RegistryLogin.Builder> spec) {
    var request = RegistryLogin.builder();
    spec.accept(request);
    return login(request.build());
  }

  RegistryResult login(RegistryLogin request);

  default RegistryResult logout(Consumer<RegistryLogout.Builder> spec) {
    var request = RegistryLogout.builder();
    spec.accept(request);
    return logout(request.build());
  }

  RegistryResult logout(RegistryLogout request);
}
