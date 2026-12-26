package dev.nthings.helm4j.runtime.ffm.internal;

import java.time.Instant;

import dev.nthings.helm4j.release.Release;
import dev.nthings.helm4j.release.ReleaseStatus;

import org.jspecify.annotations.Nullable;

/** The JSON form of a release. */
record NativeReleasePayload(
    String name,
    String namespace,
    int revision,
    String status,
    String description,
    @Nullable Instant firstDeployed,
    @Nullable Instant lastDeployed,
    String chartName,
    String chartVersion,
    String appVersion,
    String notes) {

  Release toRelease() {
    return new Release(
        name,
        namespace,
        revision,
        ReleaseStatus.fromWireValue(status),
        description,
        firstDeployed,
        lastDeployed,
        chartName,
        chartVersion,
        appVersion,
        notes);
  }
}
