package dev.nthings.helm4j.release;

/** The point in the life of a release at which Helm runs a hook. */
public enum HookEvent {
  PRE_INSTALL,
  POST_INSTALL,
  PRE_UPGRADE,
  POST_UPGRADE,
  PRE_ROLLBACK,
  POST_ROLLBACK,
  PRE_DELETE,
  POST_DELETE,
  TEST
}
