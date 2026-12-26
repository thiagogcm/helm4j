package dev.nthings.helm4j.runtime.ffm.internal;

import java.nio.file.Path;
import java.time.Duration;
import java.util.List;
import java.util.Map;
import java.util.function.Function;
import java.util.stream.Stream;

import dev.nthings.helm4j.auth.Credentials;
import dev.nthings.helm4j.auth.TlsOptions;
import dev.nthings.helm4j.chart.ChartRef;
import dev.nthings.helm4j.chart.ChartSource;
import dev.nthings.helm4j.chart.DependencyRequest;
import dev.nthings.helm4j.chart.LintRequest;
import dev.nthings.helm4j.chart.PackageChartRequest;
import dev.nthings.helm4j.chart.PullRequest;
import dev.nthings.helm4j.chart.PushRequest;
import dev.nthings.helm4j.chart.SearchCharts;
import dev.nthings.helm4j.chart.SearchHub;
import dev.nthings.helm4j.chart.ShowMode;
import dev.nthings.helm4j.chart.ShowRequest;
import dev.nthings.helm4j.chart.TemplateRequest;
import dev.nthings.helm4j.errors.HelmCommandException;
import dev.nthings.helm4j.registry.RegistryLogin;
import dev.nthings.helm4j.registry.RegistryLogout;
import dev.nthings.helm4j.release.ApplyStrategy;
import dev.nthings.helm4j.release.DryRunMode;
import dev.nthings.helm4j.release.GetRelease;
import dev.nthings.helm4j.release.InstallRelease;
import dev.nthings.helm4j.release.ListReleases;
import dev.nthings.helm4j.release.ReleaseHistory;
import dev.nthings.helm4j.release.RollbackRelease;
import dev.nthings.helm4j.release.StatusRelease;
import dev.nthings.helm4j.release.TestRelease;
import dev.nthings.helm4j.release.UninstallRelease;
import dev.nthings.helm4j.release.UpgradeRelease;
import dev.nthings.helm4j.release.WaitMode;
import dev.nthings.helm4j.repository.AddRepository;
import dev.nthings.helm4j.repository.RemoveRepository;
import dev.nthings.helm4j.repository.UpdateRepositories;
import dev.nthings.helm4j.runtime.ffm.FfmHelmEngineProvider;
import dev.nthings.helm4j.spi.HelmEngine;
import dev.nthings.helm4j.spi.HelmEngineConfig;

import org.junit.jupiter.api.AutoClose;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Named;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.MethodSource;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotEquals;

/**
 * Sends every request with all of its options set, and checks that the Go side knows each one. The
 * operations themselves fail, because they name files and hosts that do not exist.
 */
@DisplayName("Native options contract (requires libhelm4j.so)")
class NativeOptionsTest {

  /** A port that refuses connections, so that no operation waits for a timeout. */
  private static final String CLOSED_HOST = "localhost:1";

  private static final Path MISSING = Path.of("no-such-chart").toAbsolutePath();
  private static final Duration TIMEOUT = Duration.ofSeconds(1);
  private static final Credentials CREDENTIALS = Credentials.basic("user", "password");
  private static final TlsOptions TLS =
      TlsOptions.builder()
          .certificateFile("missing.crt")
          .keyFile("missing.key")
          .certificateAuthorityFile("missing-ca.crt")
          .build();
  private static final ChartRef CHART = ChartRef.oci("oci://" + CLOSED_HOST + "/chart", "1.0.0");
  private static final ChartSource SOURCE =
      ChartSource.builder().credentials(CREDENTIALS).tls(TLS).keyringPath("missing.gpg").build();
  private static final Map<String, Object> VALUES = Map.of("key", "value");
  private static final Map<String, String> LABELS = Map.of("label", "value");

  @AutoClose
  private final HelmEngine engine =
      new FfmHelmEngineProvider().create(new HelmEngineConfig("missing", Map.of()));

  @BeforeAll
  static void requireNativeLibrary() {
    NativeLibraryAssumption.assumeAvailable();
  }

  @ParameterizedTest
  @MethodSource("operations")
  void nativeSideAcceptsEveryOption(Function<HelmEngine, Object> operation) {
    try {
      operation.apply(engine);
    } catch (HelmCommandException error) {
      assertFalse(error.getMessage().contains("decode options"), error::getMessage);
      assertNotEquals("panic", error.stage(), error::getMessage);
    }
  }

  private static Stream<Named<Function<HelmEngine, Object>>> operations() {
    return Stream.of(
        operation("install", engine -> engine.releases().install(install())),
        operation("upgrade", engine -> engine.releases().upgrade(upgrade())),
        operation("uninstall", engine -> engine.releases().uninstall(uninstall())),
        operation("rollback", engine -> engine.releases().rollback(rollback())),
        operation(
            "status",
            engine ->
                engine
                    .releases()
                    .status(StatusRelease.builder().releaseName("demo").namespace("demo").build())),
        operation(
            "history",
            engine ->
                engine
                    .releases()
                    .history(
                        ReleaseHistory.builder().releaseName("demo").namespace("demo").build())),
        operation(
            "get",
            engine ->
                engine
                    .releases()
                    .getAll(GetRelease.builder().releaseName("demo").namespace("demo").build())),
        operation(
            "list",
            engine ->
                engine
                    .releases()
                    .list(
                        ListReleases.builder()
                            .namespace("demo")
                            .filter("demo")
                            .states(List.of("deployed"))
                            .selector("label=value")
                            .build())),
        operation(
            "test",
            engine ->
                engine
                    .releases()
                    .test(
                        TestRelease.builder()
                            .releaseName("demo")
                            .namespace("demo")
                            .timeout(TIMEOUT)
                            .filter(List.of("demo-test"))
                            .build())),
        operation(
            "template",
            engine ->
                engine
                    .charts()
                    .template(
                        TemplateRequest.builder()
                            .releaseName("demo")
                            .chart(CHART)
                            .source(SOURCE)
                            .namespace("demo")
                            .description("demo")
                            .nameTemplate("demo")
                            .apiVersions(List.of("v1"))
                            .values(VALUES)
                            .labels(LABELS)
                            .build())),
        operation(
            "show",
            engine ->
                engine
                    .charts()
                    .show(
                        ShowMode.VALUES,
                        CHART,
                        ShowRequest.builder().source(SOURCE).valuesJsonPath("{.key}").build())),
        operation(
            "lint",
            engine ->
                engine
                    .charts()
                    .lint(LintRequest.builder().chartPath(MISSING).values(VALUES).build())),
        operation(
            "pull",
            engine ->
                engine
                    .charts()
                    .pull(
                        PullRequest.builder()
                            .chart(CHART)
                            .source(SOURCE)
                            .untarDirectory(MISSING)
                            .destinationDirectory(MISSING)
                            .build())),
        operation(
            "push",
            engine ->
                engine
                    .charts()
                    .push(
                        PushRequest.builder()
                            .chartReference(MISSING.toString())
                            .remote("oci://" + CLOSED_HOST)
                            .tls(TLS)
                            .build())),
        operation(
            "package",
            engine ->
                engine
                    .charts()
                    .packageChart(
                        PackageChartRequest.builder()
                            .chartPath(MISSING)
                            .version("1.0.0")
                            .appVersion("1.0.0")
                            .destination(MISSING)
                            .key("key")
                            .keyring("missing.gpg")
                            .passphraseFile("missing")
                            .tls(TLS)
                            .build())),
        operation(
            "dependency",
            engine ->
                engine
                    .charts()
                    .dependency(
                        DependencyRequest.builder()
                            .chartPath(MISSING)
                            .keyring("missing.gpg")
                            .tls(TLS)
                            .build())),
        operation(
            "search repo",
            engine ->
                engine
                    .charts()
                    .searchRepository(
                        SearchCharts.builder().keyword("demo").versionConstraint("1.0.0").build())),
        operation(
            "search hub",
            engine ->
                engine
                    .charts()
                    .searchHub(
                        SearchHub.builder()
                            .keyword("demo")
                            .endpoint("http://" + CLOSED_HOST)
                            .build())),
        operation(
            "repo add",
            engine ->
                engine
                    .repositories()
                    .add(
                        AddRepository.builder()
                            .name("demo")
                            .url("http://" + CLOSED_HOST)
                            .credentials(CREDENTIALS)
                            .tls(TLS)
                            .timeout(TIMEOUT)
                            .build())),
        operation(
            "repo update",
            engine ->
                engine
                    .repositories()
                    .update(UpdateRepositories.builder().names("demo").timeout(TIMEOUT).build())),
        operation("repo list", engine -> engine.repositories().list()),
        operation(
            "repo remove",
            engine ->
                engine.repositories().remove(RemoveRepository.builder().names("demo").build())),
        operation(
            "registry login",
            engine ->
                engine
                    .registries()
                    .login(
                        RegistryLogin.builder()
                            .hostname(CLOSED_HOST)
                            .credentials(CREDENTIALS)
                            .tls(TLS)
                            .build())),
        operation(
            "registry logout",
            engine ->
                engine
                    .registries()
                    .logout(RegistryLogout.builder().hostname(CLOSED_HOST).build())));
  }

  private static InstallRelease install() {
    return InstallRelease.builder()
        .releaseName("demo")
        .chart(CHART)
        .source(SOURCE)
        .namespace("demo")
        .dryRun(DryRunMode.CLIENT)
        .waitMode(WaitMode.HOOK_ONLY)
        .timeout(TIMEOUT)
        .description("demo")
        .nameTemplate("demo")
        .values(VALUES)
        .labels(LABELS)
        .build();
  }

  private static UpgradeRelease upgrade() {
    return UpgradeRelease.builder()
        .releaseName("demo")
        .chart(CHART)
        .source(SOURCE)
        .namespace("demo")
        .dryRun(DryRunMode.CLIENT)
        .waitMode(WaitMode.HOOK_ONLY)
        .timeout(TIMEOUT)
        .description("demo")
        .applyStrategy(ApplyStrategy.CLIENT_SIDE_APPLY)
        .values(VALUES)
        .labels(LABELS)
        .build();
  }

  private static UninstallRelease uninstall() {
    return UninstallRelease.builder()
        .releaseName("demo")
        .namespace("demo")
        .timeout(TIMEOUT)
        .description("demo")
        .waitMode(WaitMode.HOOK_ONLY)
        .deletionPropagation("background")
        .build();
  }

  private static RollbackRelease rollback() {
    return RollbackRelease.builder()
        .releaseName("demo")
        .namespace("demo")
        .description("demo")
        .dryRun(DryRunMode.CLIENT)
        .timeout(TIMEOUT)
        .waitMode(WaitMode.HOOK_ONLY)
        .applyStrategy(ApplyStrategy.CLIENT_SIDE_APPLY)
        .build();
  }

  private static Named<Function<HelmEngine, Object>> operation(
      String name, Function<HelmEngine, Object> operation) {
    return Named.of(name, operation);
  }
}
