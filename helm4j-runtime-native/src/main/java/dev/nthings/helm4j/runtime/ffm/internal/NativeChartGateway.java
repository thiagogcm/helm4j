package dev.nthings.helm4j.runtime.ffm.internal;

import java.util.List;
import java.util.Objects;

import dev.nthings.helm4j.chart.ChartRef;
import dev.nthings.helm4j.chart.DependencyRequest;
import dev.nthings.helm4j.chart.DependencyResult;
import dev.nthings.helm4j.chart.HubChartSummary;
import dev.nthings.helm4j.chart.LintMessage;
import dev.nthings.helm4j.chart.LintRequest;
import dev.nthings.helm4j.chart.LintResult;
import dev.nthings.helm4j.chart.LintSeverity;
import dev.nthings.helm4j.chart.PackageChartRequest;
import dev.nthings.helm4j.chart.PackageChartResult;
import dev.nthings.helm4j.chart.PullRequest;
import dev.nthings.helm4j.chart.PullResult;
import dev.nthings.helm4j.chart.PushRequest;
import dev.nthings.helm4j.chart.PushResult;
import dev.nthings.helm4j.chart.RepoChartSummary;
import dev.nthings.helm4j.chart.SearchCharts;
import dev.nthings.helm4j.chart.SearchHub;
import dev.nthings.helm4j.chart.ShowMode;
import dev.nthings.helm4j.chart.ShowRequest;
import dev.nthings.helm4j.chart.ShowResult;
import dev.nthings.helm4j.chart.TemplateRequest;
import dev.nthings.helm4j.chart.TemplateResult;
import dev.nthings.helm4j.model.ListResult;
import dev.nthings.helm4j.spi.ChartGateway;

import org.jspecify.annotations.Nullable;

/** Finds, downloads, builds, and renders charts. */
record NativeChartGateway(HelmCalls calls) implements ChartGateway {

  @Override
  public ListResult<RepoChartSummary> searchRepository(SearchCharts request) {
    var response =
        calls.call(
            "chart.searchRepositories", NativeOptions.searchRepo(request), SearchPayload.class);
    return ListResult.of(
        response.results().stream()
            .map(entry ->
                new RepoChartSummary(
                    entry.name(),
                    entry.version(),
                    entry.appVersion(),
                    entry.description(),
                    entry.score(),
                    entry.repositoryName(),
                    entry.repositoryUrl()))
            .toList());
  }

  @Override
  public ListResult<HubChartSummary> searchHub(SearchHub request) {
    var response =
        calls.call("chart.searchHub", NativeOptions.searchHub(request), SearchPayload.class);
    return ListResult.of(
        response.results().stream()
            .map(entry ->
                new HubChartSummary(
                    entry.name(),
                    entry.version(),
                    entry.appVersion(),
                    entry.description(),
                    entry.score(),
                    entry.url(),
                    entry.repositoryName(),
                    entry.repositoryUrl()))
            .toList());
  }

  @Override
  public PullResult pull(PullRequest request) {
    var response = calls.call("chart.pull", NativeOptions.pull(request), OutputPayload.class);
    return new PullResult(response.output());
  }

  @Override
  public PushResult push(PushRequest request) {
    Objects.requireNonNull(request.chartReference(), "chartReference");
    Objects.requireNonNull(request.remote(), "remote");
    var response = calls.call("chart.push", NativeOptions.push(request), OutputPayload.class);
    return new PushResult(response.output());
  }

  @Override
  public PackageChartResult packageChart(PackageChartRequest request) {
    Objects.requireNonNull(request.chartPath(), "chartPath");
    var response =
        calls.call("chart.package", NativeOptions.packageChart(request), PackagePayload.class);
    return new PackageChartResult(response.path());
  }

  @Override
  public DependencyResult dependency(DependencyRequest request) {
    Objects.requireNonNull(request.chartPath(), "chartPath");
    var response =
        calls.call(
            "chart.listDependencies", NativeOptions.dependency(request), OutputPayload.class);
    return new DependencyResult(response.output());
  }

  @Override
  public ShowResult show(ShowMode mode, ChartRef chartReference, ShowRequest request) {
    var response =
        calls.call(
            "chart.show", NativeOptions.show(mode, chartReference, request), ShowPayload.class);
    var sections = response.sections();
    return new ShowResult(
        mode,
        chartReference.asReference(),
        response.chartPath(),
        sections.chart(),
        sections.values(),
        sections.readme(),
        sections.crds(),
        response.cliOutput());
  }

  @Override
  public TemplateResult template(TemplateRequest request) {
    var response =
        calls.call("chart.template", NativeOptions.template(request), TemplatePayload.class);
    return new TemplateResult(response.release().toRelease(), response.manifest());
  }

  @Override
  public LintResult lint(LintRequest request) {
    var response = calls.call("chart.lint", NativeOptions.lint(request), LintPayload.class);
    var messages =
        response.messages().stream()
            .map(message ->
                new LintMessage(LintSeverity.fromWireValue(message.severity()), message.message()))
            .toList();
    return new LintResult(
        messages, response.totalCharts(), response.chartsTested(), response.chartsFailed());
  }

  private record SearchPayload(List<SearchResultPayload> results) {}

  private record SearchResultPayload(
      String name,
      String version,
      String appVersion,
      String description,
      int score,
      String url,
      String repositoryName,
      String repositoryUrl) {}

  private record ShowPayload(String chartPath, ShowSectionsPayload sections, String cliOutput) {}

  private record ShowSectionsPayload(
      @Nullable String chart,
      @Nullable String values,
      @Nullable String readme,
      List<String> crds) {}

  private record TemplatePayload(NativeReleasePayload release, String manifest) {}

  private record LintPayload(
      List<LintMessagePayload> messages, int totalCharts, int chartsTested, int chartsFailed) {}

  private record LintMessagePayload(String severity, String message) {}

  private record OutputPayload(String output) {}

  private record PackagePayload(String path) {}
}
