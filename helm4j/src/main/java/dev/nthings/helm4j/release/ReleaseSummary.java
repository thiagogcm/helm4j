package dev.nthings.helm4j.release;

import java.time.Instant;

/** The state of a revision of a release, without its content. */
public record ReleaseSummary(
    String name,
    String namespace,
    int revision,
    ReleaseStatus status,
    String description,
    Instant lastDeployed,
    String chartName,
    String chartVersion,
    String appVersion) {}
