package dev.nthings.helm4j.repository;

/** Result of registry login/logout operations. */
public record RegistryResult(String hostname, String status) {}
