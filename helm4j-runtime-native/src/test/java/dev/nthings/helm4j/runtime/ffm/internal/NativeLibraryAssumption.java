package dev.nthings.helm4j.runtime.ffm.internal;

import java.nio.file.Files;
import java.nio.file.Path;

import static org.junit.jupiter.api.Assumptions.assumeTrue;

/** Skips a test when the native library has not been built (e.g. without the Go toolchain). */
final class NativeLibraryAssumption {

  private NativeLibraryAssumption() {}

  static void assumeAvailable() {
    assumeTrue(
        Files.isRegularFile(Path.of("libhelm4j", "libhelm4j.so")),
        "libhelm4j.so not built; run `just go-build`");
  }
}
