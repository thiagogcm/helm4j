package dev.nthings.helm4j.samples;

import dev.nthings.helm4j.samples.support.SampleOutput;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

/**
 * Adds a public repository, updates it, searches it, and removes it. Needs network access, but no
 * cluster.
 */
public final class RepositorySample implements Sample {

  private static final Logger log = LoggerFactory.getLogger(RepositorySample.class);

  private static final String REPO_NAME = "ingress-nginx";
  private static final String REPO_URL = "https://kubernetes.github.io/ingress-nginx";

  @Override
  public String id() {
    return "repositories";
  }

  @Override
  public String title() {
    return "repositories: add, list, update, search, remove (network)";
  }

  @Override
  public Requirement requirement() {
    return Requirement.NETWORK;
  }

  @Override
  public void run(SampleContext context) {
    var helm = context.helm();
    var repositories = helm.repositories();

    log.info("Adding repository {} at {}", REPO_NAME, REPO_URL);
    repositories.add(REPO_NAME, REPO_URL, o -> o.overwrite());

    log.info("Listing the repositories");
    repositories
        .list()
        .forEach(repository ->
            SampleOutput.printf("  - %s %s%n", repository.name(), repository.url()));

    log.info("Updating repository {}", REPO_NAME);
    repositories
        .update(REPO_NAME)
        .forEach(update ->
            SampleOutput.printf(
                "  - %s: %s%n", update.name(), update.succeeded() ? "updated" : update.failure()));

    log.info("Searching for {}", REPO_NAME);
    helm.charts()
        .searchRepositories(REPO_NAME)
        .forEach(chart ->
            SampleOutput.printf(
                "  - %s %s (app %s)%n", chart.name(), chart.version(), chart.appVersion()));

    log.info("Removing repository {}", REPO_NAME);
    repositories.remove(REPO_NAME);
  }
}
