package dev.nthings.helm4j.release;

/** What an operation waits for before it returns. */
public enum WaitMode {
  /** Watches the resources until they are ready. */
  WATCHER,
  /** Asks for the state of the resources in intervals, like Helm 3. It needs fewer permissions. */
  LEGACY,
  /** Waits only for hooks. */
  HOOK_ONLY
}
