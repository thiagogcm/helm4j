package dev.nthings.helm4j.runtime.ffm.internal;

import java.time.Instant;
import java.util.List;
import java.util.Map;

import dev.nthings.helm4j.model.ListResult;
import dev.nthings.helm4j.release.GetAllResult;
import dev.nthings.helm4j.release.GetHooksResult;
import dev.nthings.helm4j.release.GetManifestResult;
import dev.nthings.helm4j.release.GetMetadataResult;
import dev.nthings.helm4j.release.GetMode;
import dev.nthings.helm4j.release.GetNotesResult;
import dev.nthings.helm4j.release.GetRelease;
import dev.nthings.helm4j.release.GetValuesResult;
import dev.nthings.helm4j.release.HistoryEntry;
import dev.nthings.helm4j.release.HookInfo;
import dev.nthings.helm4j.release.InstallRelease;
import dev.nthings.helm4j.release.ListReleases;
import dev.nthings.helm4j.release.Release;
import dev.nthings.helm4j.release.ReleaseHistory;
import dev.nthings.helm4j.release.ReleaseStatus;
import dev.nthings.helm4j.release.RollbackRelease;
import dev.nthings.helm4j.release.RollbackReport;
import dev.nthings.helm4j.release.StatusRelease;
import dev.nthings.helm4j.release.TestHookResult;
import dev.nthings.helm4j.release.TestRelease;
import dev.nthings.helm4j.release.TestResult;
import dev.nthings.helm4j.release.UninstallRelease;
import dev.nthings.helm4j.release.UninstallReport;
import dev.nthings.helm4j.release.UpgradeRelease;
import dev.nthings.helm4j.spi.ReleaseGateway;

import org.jspecify.annotations.Nullable;

/** Manages releases and reads them. */
record NativeReleaseGateway(HelmCalls calls) implements ReleaseGateway {

  @Override
  public Release install(InstallRelease request) {
    return calls
        .call("release.install", NativeOptions.install(request), NativeReleasePayload.class)
        .toRelease();
  }

  @Override
  public Release upgrade(UpgradeRelease request) {
    return calls
        .call("release.upgrade", NativeOptions.upgrade(request), NativeReleasePayload.class)
        .toRelease();
  }

  @Override
  public UninstallReport uninstall(UninstallRelease request) {
    var response =
        calls.call("release.uninstall", NativeOptions.uninstall(request), UninstallPayload.class);
    var release = response.release() == null ? null : response.release().toRelease();
    return new UninstallReport(release, response.info());
  }

  @Override
  public Release status(StatusRelease request) {
    return calls
        .call("release.status", NativeOptions.status(request), NativeReleasePayload.class)
        .toRelease();
  }

  @Override
  public RollbackReport rollback(RollbackRelease request) {
    var release =
        calls.call("release.rollback", NativeOptions.rollback(request), NativeReleasePayload.class);
    return new RollbackReport(release.name(), release.revision());
  }

  @Override
  public ListResult<HistoryEntry> history(ReleaseHistory request) {
    var response =
        calls.call("release.history", NativeOptions.history(request), HistoryPayload.class);
    return ListResult.of(
        response.entries().stream()
            .map(entry ->
                new HistoryEntry(
                    entry.revision(),
                    entry.updated(),
                    ReleaseStatus.fromWireValue(entry.status()),
                    entry.chart(),
                    entry.chartVersion(),
                    entry.appVersion(),
                    entry.description()))
            .toList());
  }

  @Override
  public ListResult<Release> list(ListReleases request) {
    var response = calls.call("release.list", NativeOptions.list(request), ListPayload.class);
    return ListResult.of(
        response.releases().stream().map(NativeReleasePayload::toRelease).toList());
  }

  @Override
  public TestResult test(TestRelease request) {
    var response = calls.call("release.test", NativeOptions.test(request), TestPayload.class);
    var results =
        response.results().stream()
            .map(result -> new TestHookResult(result.name(), result.status()))
            .toList();
    return new TestResult(response.release().toRelease(), results);
  }

  @Override
  public GetAllResult getAll(GetRelease request) {
    var response = get(GetMode.ALL, request, GetAllPayload.class);
    return new GetAllResult(
        response.release().toRelease(),
        response.values(),
        response.manifest(),
        hooks(response.hooks()),
        response.notes());
  }

  @Override
  public GetValuesResult getValues(GetRelease request) {
    return new GetValuesResult(get(GetMode.VALUES, request, GetValuesPayload.class).values());
  }

  @Override
  public GetManifestResult getManifest(GetRelease request) {
    return new GetManifestResult(
        get(GetMode.MANIFEST, request, GetManifestPayload.class).manifest());
  }

  @Override
  public GetHooksResult getHooks(GetRelease request) {
    return new GetHooksResult(hooks(get(GetMode.HOOKS, request, GetHooksPayload.class).hooks()));
  }

  @Override
  public GetNotesResult getNotes(GetRelease request) {
    return new GetNotesResult(get(GetMode.NOTES, request, GetNotesPayload.class).notes());
  }

  @Override
  public GetMetadataResult getMetadata(GetRelease request) {
    var response = get(GetMode.METADATA, request, GetMetadataPayload.class);
    return new GetMetadataResult(
        response.name(),
        response.namespace(),
        response.revision(),
        ReleaseStatus.fromWireValue(response.status()),
        response.chart(),
        response.chartVersion(),
        response.appVersion(),
        response.deployedAt());
  }

  private <T> T get(GetMode mode, GetRelease request, Class<T> type) {
    return calls.call("release.get", NativeOptions.get(mode, request), type);
  }

  private static List<HookInfo> hooks(List<HookPayload> hooks) {
    return hooks.stream().map(HookPayload::toHook).toList();
  }

  private record UninstallPayload(@Nullable NativeReleasePayload release, String info) {}

  private record HistoryPayload(List<HistoryEntryPayload> entries) {}

  private record HistoryEntryPayload(
      int revision,
      @Nullable Instant updated,
      String status,
      String chart,
      String chartVersion,
      String appVersion,
      String description) {}

  private record GetAllPayload(
      NativeReleasePayload release,
      Map<String, @Nullable Object> values,
      String manifest,
      List<HookPayload> hooks,
      String notes) {}

  private record GetValuesPayload(Map<String, @Nullable Object> values) {}

  private record GetManifestPayload(String manifest) {}

  private record GetHooksPayload(List<HookPayload> hooks) {}

  private record GetNotesPayload(String notes) {}

  private record GetMetadataPayload(
      String name,
      String namespace,
      int revision,
      String status,
      String chart,
      String chartVersion,
      String appVersion,
      @Nullable Instant deployedAt) {}

  private record ListPayload(List<NativeReleasePayload> releases) {}

  private record TestPayload(NativeReleasePayload release, List<TestHookPayload> results) {}

  private record TestHookPayload(String name, String status) {}
}
