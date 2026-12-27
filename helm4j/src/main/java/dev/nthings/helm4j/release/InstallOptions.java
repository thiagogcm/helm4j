package dev.nthings.helm4j.release;

/** The options of {@link Releases#install}. */
public final class InstallOptions extends DeployOptions<InstallOptions> {

  private boolean replace;

  /** Reuses the name of a release that was uninstalled with {@code keepHistory}. */
  public InstallOptions replace() {
    replace = true;
    return this;
  }
}
