package dev.nthings.helm4j.release;

/** How Helm changes the resources of a release in the cluster. */
public enum ApplyStrategy {
  /** The API server merges the changes. It rejects changes to fields that others manage. */
  SERVER_SIDE,
  /** Like {@link #SERVER_SIDE}, but takes over the fields that others manage. */
  SERVER_SIDE_FORCE_CONFLICTS,
  /** Helm computes the changes itself, like Helm 3. */
  CLIENT_SIDE,
  /** Like {@link #CLIENT_SIDE}, but replaces existing resources instead of merging the changes. */
  CLIENT_SIDE_REPLACE
}
