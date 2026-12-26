package dev.nthings.helm4j.chart;

import java.util.function.Consumer;

import dev.nthings.helm4j.ListResult;

/** Chart namespace: search, show, render, package, transfer, lint. */
public interface Charts {

  default ListResult<RepoChartSummary> searchRepository(Consumer<SearchCharts.Builder> spec) {
    var request = SearchCharts.builder();
    spec.accept(request);
    return searchRepository(request.build());
  }

  ListResult<RepoChartSummary> searchRepository(SearchCharts request);

  default ListResult<HubChartSummary> searchHub(Consumer<SearchHub.Builder> spec) {
    var request = SearchHub.builder();
    spec.accept(request);
    return searchHub(request.build());
  }

  ListResult<HubChartSummary> searchHub(SearchHub request);

  default ShowResult show(ShowMode mode, ChartRef chart, Consumer<ShowRequest.Builder> spec) {
    var request = ShowRequest.builder();
    spec.accept(request);
    return show(mode, chart, request.build());
  }

  ShowResult show(ShowMode mode, ChartRef chart, ShowRequest request);

  default TemplateResult template(Consumer<TemplateRequest.Builder> spec) {
    var request = TemplateRequest.builder();
    spec.accept(request);
    return template(request.build());
  }

  TemplateResult template(TemplateRequest request);

  default LintResult lint(Consumer<LintRequest.Builder> spec) {
    var request = LintRequest.builder();
    spec.accept(request);
    return lint(request.build());
  }

  LintResult lint(LintRequest request);

  default PullResult pull(Consumer<PullRequest.Builder> spec) {
    var request = PullRequest.builder();
    spec.accept(request);
    return pull(request.build());
  }

  PullResult pull(PullRequest request);

  default PushResult push(Consumer<PushRequest.Builder> spec) {
    var request = PushRequest.builder();
    spec.accept(request);
    return push(request.build());
  }

  PushResult push(PushRequest request);

  default PackageChartResult packageChart(Consumer<PackageChartRequest.Builder> spec) {
    var request = PackageChartRequest.builder();
    spec.accept(request);
    return packageChart(request.build());
  }

  PackageChartResult packageChart(PackageChartRequest request);

  default DependencyResult dependency(Consumer<DependencyRequest.Builder> spec) {
    var request = DependencyRequest.builder();
    spec.accept(request);
    return dependency(request.build());
  }

  DependencyResult dependency(DependencyRequest request);
}
