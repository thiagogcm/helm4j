package dev.nthings.helm4j.internal;

import java.util.Map;
import java.util.Objects;
import java.util.function.Consumer;

import dev.nthings.helm4j.Credentials;
import dev.nthings.helm4j.TlsOptions;
import dev.nthings.helm4j.repository.Registries;

/** Logs in to and out of OCI registries. */
record NativeRegistries(HelmCalls calls) implements Registries {

  @Override
  public void login(String host, Credentials credentials, Consumer<? super TlsOptions> tls) {
    var request =
        Map.of(
            "host",
            ModelSupport.requireNonBlank(host, "host"),
            "credentials",
            Objects.requireNonNull(credentials, "credentials"),
            "options",
            ModelSupport.configure(new TlsOptions(), tls));
    calls.run("registry.login", request);
  }

  @Override
  public void logout(String host) {
    calls.run("registry.logout", Map.of("host", ModelSupport.requireNonBlank(host, "host")));
  }
}
