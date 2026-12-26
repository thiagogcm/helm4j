package dev.nthings.helm4j.cluster;

import java.io.IOException;
import java.io.UncheckedIOException;
import java.nio.file.Files;
import java.nio.file.Path;

import dev.nthings.helm4j.chart.ChartRef;

/**
 * A chart named "demo" with one ConfigMap, whose {@code message} comes from the value of the same
 * name.
 */
record TestChart(Path directory) {

  static TestChart create(Path directory) {
    return new TestChart(directory)
        .with(
            "Chart.yaml",
            """
            apiVersion: v2
            name: demo
            version: 1.0.0
            """)
        .with("values.yaml", "message: default")
        .with(
            "templates/configmap.yaml",
            """
            apiVersion: v1
            kind: ConfigMap
            metadata:
              name: demo
            data:
              message: {{ .Values.message }}
            """);
  }

  TestChart with(String path, String content) {
    try {
      var file = directory.resolve(path);
      Files.createDirectories(file.getParent());
      Files.writeString(file, content);
      return this;
    } catch (IOException error) {
      throw new UncheckedIOException(error);
    }
  }

  ChartRef reference() {
    return ChartRef.local(directory);
  }
}
