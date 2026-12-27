package dev.nthings.helm4j.internal;

import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Objects;
import java.util.Optional;
import java.util.function.Consumer;

import dev.nthings.helm4j.chart.Chart;
import dev.nthings.helm4j.release.GetOptions;
import dev.nthings.helm4j.release.HistoryOptions;
import dev.nthings.helm4j.release.InstallOptions;
import dev.nthings.helm4j.release.ListOptions;
import dev.nthings.helm4j.release.Release;
import dev.nthings.helm4j.release.ReleaseSummary;
import dev.nthings.helm4j.release.Releases;
import dev.nthings.helm4j.release.RollbackOptions;
import dev.nthings.helm4j.release.TestOptions;
import dev.nthings.helm4j.release.TestRun;
import dev.nthings.helm4j.release.UninstallOptions;
import dev.nthings.helm4j.release.UpgradeOptions;

import org.jspecify.annotations.Nullable;

/**
 * Manages the releases of a namespace.
 *
 * @param namespace the namespace, or {@code null} for the one of the cluster settings
 */
record NativeReleases(HelmCalls calls, @Nullable String namespace) implements Releases {

  @Override
  public Release install(String name, Chart chart, Consumer<? super InstallOptions> options) {
    return deploy(
        "release.install", name, chart, ModelSupport.configure(new InstallOptions(), options));
  }

  @Override
  public Release upgrade(String name, Chart chart, Consumer<? super UpgradeOptions> options) {
    return deploy(
        "release.upgrade", name, chart, ModelSupport.configure(new UpgradeOptions(), options));
  }

  private Release deploy(String operation, String name, Chart chart, Object options) {
    var request = request(name, options);
    request.put("chart", Objects.requireNonNull(chart, "chart"));
    return calls.call(operation, request, Release.class);
  }

  @Override
  public Release rollback(String name, Consumer<? super RollbackOptions> options) {
    var request = request(name, ModelSupport.configure(new RollbackOptions(), options));
    return calls.call("release.rollback", request, Release.class);
  }

  @Override
  public Optional<ReleaseSummary> uninstall(
      String name, Consumer<? super UninstallOptions> options) {
    var request = request(name, ModelSupport.configure(new UninstallOptions(), options));
    return Optional.ofNullable(calls.call("release.uninstall", request, ReleaseSummary.class));
  }

  @Override
  public Release get(String name, Consumer<? super GetOptions> options) {
    return calls.call(
        "release.get",
        request(name, ModelSupport.configure(new GetOptions(), options)),
        Release.class);
  }

  @Override
  public Map<String, @Nullable Object> computedValues(
      String name, Consumer<? super GetOptions> options) {
    var request = request(name, ModelSupport.configure(new GetOptions(), options));
    return calls.values("release.computedValues", request);
  }

  @Override
  public List<ReleaseSummary> history(String name, Consumer<? super HistoryOptions> options) {
    var request = request(name, ModelSupport.configure(new HistoryOptions(), options));
    return calls.list("release.history", request, ReleaseSummary.class);
  }

  @Override
  public List<ReleaseSummary> list(Consumer<? super ListOptions> options) {
    var request = request(ModelSupport.configure(new ListOptions(), options));
    return calls.list("release.list", request, ReleaseSummary.class);
  }

  @Override
  public List<TestRun> test(String name, Consumer<? super TestOptions> options) {
    var request = request(name, ModelSupport.configure(new TestOptions(), options));
    return calls.list("release.test", request, TestRun.class);
  }

  private Map<String, Object> request(String name, Object options) {
    var request = request(options);
    request.put("name", ModelSupport.requireNonBlank(name, "name"));
    return request;
  }

  private Map<String, Object> request(Object options) {
    var request = new LinkedHashMap<String, Object>();
    if (namespace != null) {
      request.put("namespace", namespace);
    }
    request.put("options", options);
    return request;
  }
}
