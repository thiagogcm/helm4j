package dev.nthings.helm4j.runtime.ffm.internal;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.HashMap;

import dev.nthings.helm4j.chart.ChartRef;
import dev.nthings.helm4j.chart.TemplateRequest;
import dev.nthings.helm4j.runtime.ffm.FfmHelmEngineProvider;
import dev.nthings.helm4j.spi.HelmEngine;
import dev.nthings.helm4j.spi.HelmEngineConfig;

import org.jspecify.annotations.Nullable;
import org.junit.jupiter.api.AutoClose;
import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;

import static org.junit.jupiter.api.Assertions.assertTrue;

@DisplayName("Chart values (requires libhelm4j.so)")
class ChartValuesTest {

  @TempDir Path chart;

  @AutoClose
  private final HelmEngine engine = new FfmHelmEngineProvider().create(HelmEngineConfig.empty());

  @BeforeAll
  static void requireNativeLibrary() {
    NativeLibraryAssumption.assumeAvailable();
  }

  @Test
  void nullRemovesDefaultValue() throws IOException {
    Files.writeString(
        chart.resolve("Chart.yaml"),
        """
        apiVersion: v2
        name: demo
        version: 1.0.0
        """);
    Files.writeString(chart.resolve("values.yaml"), "{removed: 1, kept: 2}");
    Files.createDirectory(chart.resolve("templates"));
    Files.writeString(
        chart.resolve("templates/configmap.yaml"),
        """
        apiVersion: v1
        kind: ConfigMap
        metadata:
          name: demo
        data:
          values: '{{ .Values | toJson }}'
        """);
    var values = new HashMap<String, @Nullable Object>();
    values.put("removed", null);

    var manifest =
        engine
            .charts()
            .template(
                TemplateRequest.builder()
                    .releaseName("demo")
                    .chart(ChartRef.local(chart))
                    .values(values)
                    .build())
            .manifest();

    assertTrue(manifest.contains("values: '{\"kept\":2}'"), manifest);
  }
}
