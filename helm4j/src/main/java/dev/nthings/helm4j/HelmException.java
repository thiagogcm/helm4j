package dev.nthings.helm4j;

import java.util.Objects;
import java.util.Optional;

import dev.nthings.helm4j.release.Release;

import org.jspecify.annotations.Nullable;

/**
 * An operation of Helm4j failed.
 *
 * <p>{@link #reason()} tells the failures apart that a program can react to. The message is the one
 * of Helm. Invalid arguments throw {@link NullPointerException} or {@link IllegalArgumentException}
 * instead.
 */
public final class HelmException extends RuntimeException {

  /** The kinds of failures. */
  public enum Reason {
    /** There is no release, or no revision, with the requested name or number. */
    RELEASE_NOT_FOUND,
    /** An install named a release that exists. */
    RELEASE_EXISTS,
    /** Another client is changing the same release. */
    OPERATION_IN_PROGRESS,
    /** The resources of a release did not become ready in time. */
    TIMEOUT,
    /** The thread that waited for the operation was interrupted. */
    CANCELLED,
    /** The Kubernetes API server cannot be reached. */
    CLUSTER_UNREACHABLE,
    /**
     * The credentials for the cluster, a repository, or a registry are missing or invalid, or lack
     * a permission.
     */
    ACCESS_DENIED,
    /** The native library of Helm4j is missing or does not fit the platform. */
    RUNTIME_UNAVAILABLE,
    /** Any other failure, which the message describes. */
    OTHER
  }

  private final Reason reason;
  private final String operation;
  private final transient @Nullable Release release;

  public HelmException(
      Reason reason,
      String operation,
      String message,
      @Nullable Release release,
      @Nullable Throwable cause) {
    super(operation + ": " + message, cause);
    this.reason = Objects.requireNonNull(reason, "reason");
    this.operation = Objects.requireNonNull(operation, "operation");
    this.release = release;
  }

  public Reason reason() {
    return reason;
  }

  /** The operation that failed, such as {@code release.install}. */
  public String operation() {
    return operation;
  }

  /**
   * The release as a failed install or upgrade left it. It is empty if the operation failed before
   * it changed the cluster. With {@code rollbackOnFailure}, Helm has already undone this release.
   */
  public Optional<Release> release() {
    return Optional.ofNullable(release);
  }
}
