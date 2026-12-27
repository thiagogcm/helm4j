package dev.nthings.helm4j.chart;

/**
 * A chart in an OCI registry.
 *
 * @param reference the reference for {@link Chart#oci(String)}, with the version as its tag
 * @param digest the hash of the content, such as {@code sha256:9f86d0...}
 */
public record PushedChart(String reference, String digest) {}
