package dev.nthings.helm4j.repository;

/** A chart repository that Helm knows by name. */
public record Repository(String name, String url) {}
