package dev.nthings.helm4j.samples;

import java.util.Map;

import dev.nthings.helm4j.chart.Chart;
import dev.nthings.helm4j.release.ValuesPolicy;
import dev.nthings.helm4j.samples.support.SampleOutput;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

/**
 * Full release lifecycle against a live cluster: clear any prior release, install, read its
 * content, upgrade, review history, roll back, run test hooks, and uninstall.
 *
 * <p>The steps run straight-line because each depends on the previous one (you cannot upgrade a
 * release that failed to install). A failure aborts this sample, but {@link SamplesApp} keeps the
 * rest of the suite running.
 */
public final class ReleaseLifecycleSample implements Sample {

  private static final Logger log = LoggerFactory.getLogger(ReleaseLifecycleSample.class);

  private static final String RELEASE = "hello-world";

  @Override
  public String id() {
    return "releases";
  }

  @Override
  public String title() {
    return "releases: install -> inspect -> upgrade -> rollback -> test -> uninstall (cluster)";
  }

  @Override
  public Requirement requirement() {
    return Requirement.CLUSTER;
  }

  @Override
  public void run(SampleContext context) {
    var releases = context.helm().releases(context.namespace());
    var chart = Chart.local(context.chartPath());

    log.info("Clearing any pre-existing release {} in {}", RELEASE, context.namespace());
    var cleared = releases.uninstall(RELEASE, o -> o.ignoreNotFound());
    SampleOutput.printf("  pre-existing cleared: %s%n", cleared.isPresent());

    log.info("Installing release {} in {}", RELEASE, context.namespace());
    var installed =
        releases.install(
            RELEASE,
            chart,
            o ->
                o.createNamespace()
                    .description("hello-world install")
                    .labels(Map.of("sample", "hello-world"))
                    .values(Map.of("message", "hello, helm4j!")));
    SampleOutput.printRelease("installed", installed);
    SampleOutput.printf(
        "  values=%s manifestBytes=%d%n", installed.values(), installed.manifest().length());
    installed
        .hooks()
        .forEach(h -> SampleOutput.printf("  hook %s %s on %s%n", h.kind(), h.name(), h.events()));
    SampleOutput.println(SampleOutput.indent(installed.notes()));

    log.info("Listing releases in {}", context.namespace());
    releases
        .list()
        .forEach(
            r -> SampleOutput.printf("  - %s rev %d (%s)%n", r.name(), r.revision(), r.status()));

    log.info("Computing the values of {} with the defaults of its chart", RELEASE);
    SampleOutput.printf("  %s%n", releases.computedValues(RELEASE));

    log.info("Upgrading release {}", RELEASE);
    var upgraded =
        releases.upgrade(
            RELEASE,
            chart,
            o ->
                o.valuesPolicy(ValuesPolicy.RESET)
                    .values(Map.of("message", "hello again, helm4j!"))
                    .description("flip the message"));
    SampleOutput.printRelease("upgraded", upgraded);

    log.info("Reviewing release history");
    releases
        .history(RELEASE, o -> o.max(10))
        .forEach(
            r ->
                SampleOutput.printf("  rev %d %s %s%n", r.revision(), r.status(), r.description()));

    log.info("Rolling back release {} to revision 1", RELEASE);
    SampleOutput.printRelease("rolled back", releases.rollback(RELEASE, o -> o.revision(1)));

    log.info("Running release tests");
    var tests = releases.test(RELEASE);
    tests.forEach(t -> SampleOutput.printf("  - %s %s%n", t.name(), t.status()));
    if (tests.isEmpty()) {
      log.warn("No tests ran for {}", RELEASE);
    }

    log.info("Uninstalling release {}", RELEASE);
    var uninstalled = releases.uninstall(RELEASE).orElseThrow();
    SampleOutput.printf("  uninstalled %s (%s)%n", uninstalled.name(), uninstalled.status());
  }
}
