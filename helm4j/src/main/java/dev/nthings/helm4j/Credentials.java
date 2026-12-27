package dev.nthings.helm4j;

import java.util.Objects;

import dev.nthings.helm4j.internal.ModelSupport;

/** A login to a chart repository or an OCI registry. */
public record Credentials(String username, String password) {

  public Credentials {
    username = ModelSupport.requireNonBlank(username, "username");
    Objects.requireNonNull(password, "password");
  }

  /** Leaves out the password. */
  @Override
  public String toString() {
    return "Credentials[username=" + username + "]";
  }
}
