package dev.nthings.helm4j.internal;

import java.nio.file.Path;
import java.util.List;
import java.util.Map;
import java.util.Objects;
import java.util.function.Consumer;

import dev.nthings.helm4j.chart.Chart;
import dev.nthings.helm4j.chart.ChartDependency;
import dev.nthings.helm4j.chart.ChartDetails;
import dev.nthings.helm4j.chart.ChartSummary;
import dev.nthings.helm4j.chart.Charts;
import dev.nthings.helm4j.chart.DependencyOptions;
import dev.nthings.helm4j.chart.HubSearchOptions;
import dev.nthings.helm4j.chart.LintOptions;
import dev.nthings.helm4j.chart.LintReport;
import dev.nthings.helm4j.chart.PackageOptions;
import dev.nthings.helm4j.chart.PullOptions;
import dev.nthings.helm4j.chart.PushOptions;
import dev.nthings.helm4j.chart.PushedChart;
import dev.nthings.helm4j.chart.RenderedChart;
import dev.nthings.helm4j.chart.RepositorySearchOptions;
import dev.nthings.helm4j.chart.TemplateOptions;

/** Finds, reads, checks, renders, and transfers charts. */
record NativeCharts(HelmCalls calls) implements Charts {

  @Override
  public ChartDetails inspect(Chart chart) {
    return calls.call(
        "chart.inspect",
        Map.of("chart", Objects.requireNonNull(chart, "chart")),
        ChartDetails.class);
  }

  @Override
  public RenderedChart template(
      String releaseName, Chart chart, Consumer<? super TemplateOptions> options) {
    var request =
        Map.of(
            "name",
            ModelSupport.requireNonBlank(releaseName, "releaseName"),
            "chart",
            Objects.requireNonNull(chart, "chart"),
            "options",
            ModelSupport.configure(new TemplateOptions(), options));
    return calls.call("chart.template", request, RenderedChart.class);
  }

  @Override
  public LintReport lint(Path chart, Consumer<? super LintOptions> options) {
    var request =
        Map.of(
            "path",
            ModelSupport.absolute(chart, "chart"),
            "options",
            ModelSupport.configure(new LintOptions(), options));
    return calls.call("chart.lint", request, LintReport.class);
  }

  @Override
  public Path packageChart(Path directory, Consumer<? super PackageOptions> options) {
    var request =
        Map.of(
            "directory",
            ModelSupport.absolute(directory, "directory"),
            "options",
            ModelSupport.configure(new PackageOptions(), options));
    return Path.of(calls.call("chart.package", request, String.class));
  }

  @Override
  public Path pull(Chart chart, Path directory, Consumer<? super PullOptions> options) {
    var request =
        Map.of(
            "chart",
            Objects.requireNonNull(chart, "chart"),
            "directory",
            ModelSupport.absolute(directory, "directory"),
            "options",
            ModelSupport.configure(new PullOptions(), options));
    return Path.of(calls.call("chart.pull", request, String.class));
  }

  @Override
  public PushedChart push(Path archive, String registry, Consumer<? super PushOptions> options) {
    var request =
        Map.of(
            "archive",
            ModelSupport.absolute(archive, "archive"),
            "registry",
            ModelSupport.requireOci(registry, "registry"),
            "options",
            ModelSupport.configure(new PushOptions(), options));
    return calls.call("chart.push", request, PushedChart.class);
  }

  @Override
  public List<ChartDependency> updateDependencies(
      Path directory, Consumer<? super DependencyOptions> options) {
    return dependencies("chart.updateDependencies", directory, options);
  }

  @Override
  public List<ChartDependency> buildDependencies(
      Path directory, Consumer<? super DependencyOptions> options) {
    return dependencies("chart.buildDependencies", directory, options);
  }

  private List<ChartDependency> dependencies(
      String operation, Path directory, Consumer<? super DependencyOptions> options) {
    var request =
        Map.of(
            "directory",
            ModelSupport.absolute(directory, "directory"),
            "options",
            ModelSupport.configure(new DependencyOptions(), options));
    return calls.list(operation, request, ChartDependency.class);
  }

  @Override
  public List<ChartSummary> searchRepositories(
      String keyword, Consumer<? super RepositorySearchOptions> options) {
    return search(
        "chart.searchRepositories",
        keyword,
        ModelSupport.configure(new RepositorySearchOptions(), options));
  }

  @Override
  public List<ChartSummary> searchHub(String keyword, Consumer<? super HubSearchOptions> options) {
    return search(
        "chart.searchHub", keyword, ModelSupport.configure(new HubSearchOptions(), options));
  }

  private List<ChartSummary> search(String operation, String keyword, Object options) {
    var request =
        Map.of("keyword", Objects.requireNonNull(keyword, "keyword").strip(), "options", options);
    return calls.list(operation, request, ChartSummary.class);
  }
}
