package dev.nthings.helm4j.release;

/** What Kubernetes does with the dependents of a deleted resource, such as the pods of a job. */
public enum DeletionPropagation {
  /** Deletes the resource first and its dependents later. */
  BACKGROUND,
  /** Deletes the dependents before the resource. */
  FOREGROUND,
  /** Keeps the dependents. */
  ORPHAN
}
