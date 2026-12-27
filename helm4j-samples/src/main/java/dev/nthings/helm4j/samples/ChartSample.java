package dev.nthings.helm4j.samples;

import java.util.Map;

import dev.nthings.helm4j.chart.Chart;
import dev.nthings.helm4j.samples.support.SampleOutput;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

/** Inspects, lints, renders, and packages a chart, and lists its dependencies. Runs offline. */
public final class ChartSample implements Sample {

  private static final Logger log = LoggerFactory.getLogger(ChartSample.class);

  @Override
  public String id() {
    return "charts";
  }

  @Override
  public String title() {
    return "charts: inspect, lint, template, package, dependencies (offline)";
  }

  @Override
  public Requirement requirement() {
    return Requirement.OFFLINE;
  }

  @Override
  public void run(SampleContext context) {
    var charts = context.helm().charts();
    var directory = context.chartPath();
    var chart = Chart.local(directory);

    log.info("Inspecting the chart in {}", directory);
    var details = charts.inspect(chart);
    var metadata = details.metadata();
    SampleOutput.printf(
        "  %s %s (app %s): %s%n",
        metadata.name(), metadata.version(), metadata.appVersion(), metadata.description());
    SampleOutput.println(SampleOutput.indent(details.values()));

    log.info("Linting the chart");
    var report = charts.lint(directory, o -> o.strict());
    SampleOutput.printf("  passed=%s%n", report.passed());
    report
        .messages()
        .forEach(message ->
            SampleOutput.printf(
                "  - %s %s: %s%n", message.severity(), message.path(), message.message()));

    log.info("Rendering the chart");
    var rendered =
        charts.template(
            "render-only",
            chart,
            o -> o.namespace(context.namespace()).values(Map.of("message", "rendered offline")));
    SampleOutput.println(SampleOutput.indent(rendered.manifest()));

    log.info("Packaging the chart");
    var archives = context.newTempDirectory("helm4j-samples-");
    var archive = charts.packageChart(directory, o -> o.destination(archives));
    SampleOutput.printf("  created %s%n", archive);

    log.info("Listing the dependencies of the chart");
    var dependencies = charts.dependencies(directory);
    SampleOutput.printf("  %d dependencies%n", dependencies.size());
    dependencies.forEach(dependency ->
        SampleOutput.printf(
            "  - %s %s: %s%n", dependency.name(), dependency.version(), dependency.status()));
  }
}
