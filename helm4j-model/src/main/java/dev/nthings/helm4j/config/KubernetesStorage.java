package dev.nthings.helm4j.config;

/** Release storage in the cluster itself. */
public enum KubernetesStorage implements ReleaseStorage {
  SECRETS,
  CONFIG_MAPS
}
