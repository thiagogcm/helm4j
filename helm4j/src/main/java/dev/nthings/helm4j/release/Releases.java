package dev.nthings.helm4j.release;

import java.util.function.Consumer;

import dev.nthings.helm4j.ListResult;

/**
 * Release namespace for lifecycle and inspection operations.
 *
 * <p>Each operation has two entry points: one taking a {@link Consumer} that configures a fluent
 * request builder, and an overload taking a pre-built request for reuse. Mutations throw {@code
 * HelmException} on Helm failure; inspect {@link Release#status()} for pending states.
 */
public interface Releases {

  default Release install(Consumer<InstallRelease.Builder> spec) {
    var request = InstallRelease.builder();
    spec.accept(request);
    return install(request.build());
  }

  Release install(InstallRelease request);

  default Release upgrade(Consumer<UpgradeRelease.Builder> spec) {
    var request = UpgradeRelease.builder();
    spec.accept(request);
    return upgrade(request.build());
  }

  Release upgrade(UpgradeRelease request);

  default UninstallReport uninstall(Consumer<UninstallRelease.Builder> spec) {
    var request = UninstallRelease.builder();
    spec.accept(request);
    return uninstall(request.build());
  }

  UninstallReport uninstall(UninstallRelease request);

  default Release status(Consumer<StatusRelease.Builder> spec) {
    var request = StatusRelease.builder();
    spec.accept(request);
    return status(request.build());
  }

  Release status(StatusRelease request);

  default RollbackReport rollback(Consumer<RollbackRelease.Builder> spec) {
    var request = RollbackRelease.builder();
    spec.accept(request);
    return rollback(request.build());
  }

  RollbackReport rollback(RollbackRelease request);

  default ListResult<HistoryEntry> history(Consumer<ReleaseHistory.Builder> spec) {
    var request = ReleaseHistory.builder();
    spec.accept(request);
    return history(request.build());
  }

  ListResult<HistoryEntry> history(ReleaseHistory request);

  default ListResult<Release> list(Consumer<ListReleases.Builder> spec) {
    var request = ListReleases.builder();
    spec.accept(request);
    return list(request.build());
  }

  ListResult<Release> list(ListReleases request);

  default TestResult test(Consumer<TestRelease.Builder> spec) {
    var request = TestRelease.builder();
    spec.accept(request);
    return test(request.build());
  }

  TestResult test(TestRelease request);

  default GetAllResult getAll(Consumer<GetRelease.Builder> spec) {
    var request = GetRelease.builder();
    spec.accept(request);
    return getAll(request.build());
  }

  GetAllResult getAll(GetRelease request);

  default GetValuesResult getValues(Consumer<GetRelease.Builder> spec) {
    var request = GetRelease.builder();
    spec.accept(request);
    return getValues(request.build());
  }

  GetValuesResult getValues(GetRelease request);

  default GetManifestResult getManifest(Consumer<GetRelease.Builder> spec) {
    var request = GetRelease.builder();
    spec.accept(request);
    return getManifest(request.build());
  }

  GetManifestResult getManifest(GetRelease request);

  default GetHooksResult getHooks(Consumer<GetRelease.Builder> spec) {
    var request = GetRelease.builder();
    spec.accept(request);
    return getHooks(request.build());
  }

  GetHooksResult getHooks(GetRelease request);

  default GetNotesResult getNotes(Consumer<GetRelease.Builder> spec) {
    var request = GetRelease.builder();
    spec.accept(request);
    return getNotes(request.build());
  }

  GetNotesResult getNotes(GetRelease request);

  default GetMetadataResult getMetadata(Consumer<GetRelease.Builder> spec) {
    var request = GetRelease.builder();
    spec.accept(request);
    return getMetadata(request.build());
  }

  GetMetadataResult getMetadata(GetRelease request);
}
