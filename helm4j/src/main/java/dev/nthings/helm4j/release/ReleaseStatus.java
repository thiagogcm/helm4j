package dev.nthings.helm4j.release;

/** The state of a revision of a release. */
public enum ReleaseStatus {
  UNKNOWN,
  /** The current revision. */
  DEPLOYED,
  /** Its resources are gone, but its history remains. */
  UNINSTALLED,
  /** A later revision replaced it. */
  SUPERSEDED,
  FAILED,
  UNINSTALLING,
  PENDING_INSTALL,
  PENDING_UPGRADE,
  PENDING_ROLLBACK;

  /** Tells whether an install, upgrade, or rollback is running or was cut off. */
  public boolean isPending() {
    return switch (this) {
      case PENDING_INSTALL, PENDING_UPGRADE, PENDING_ROLLBACK -> true;
      default -> false;
    };
  }
}
