package dev.nthings.helm4j.internal;

import java.io.IOException;
import java.lang.foreign.Arena;
import java.lang.foreign.FunctionDescriptor;
import java.lang.foreign.Linker;
import java.lang.foreign.MemorySegment;
import java.lang.foreign.SymbolLookup;
import java.lang.invoke.MethodHandle;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;
import java.util.Locale;
import java.util.NoSuchElementException;

import dev.nthings.helm4j.HelmException;
import dev.nthings.helm4j.HelmException.Reason;

import org.jspecify.annotations.Nullable;

import static java.lang.foreign.ValueLayout.ADDRESS;
import static java.lang.foreign.ValueLayout.JAVA_LONG;

/**
 * The three functions of {@code libhelm4j}. The process loads the library once and keeps it,
 * because the Go runtime inside cannot be unloaded.
 */
final class NativeLibrary {

  /** The system property that names a library to use instead of the one in the JAR. */
  private static final String LOCATION = "helm4j.library.path";

  private static @Nullable NativeLibrary loaded;

  private final MethodHandle call;
  private final MethodHandle cancel;
  private final MethodHandle free;

  private NativeLibrary(SymbolLookup symbols) {
    call =
        bind(symbols, "helm4j_call", FunctionDescriptor.of(ADDRESS, JAVA_LONG, ADDRESS, ADDRESS));
    cancel = bind(symbols, "helm4j_cancel", FunctionDescriptor.ofVoid(JAVA_LONG));
    free = bind(symbols, "helm4j_free", FunctionDescriptor.ofVoid(ADDRESS));
  }

  /**
   * Returns the library of this process.
   *
   * @throws HelmException if it is missing or does not fit the platform
   */
  static synchronized NativeLibrary get() {
    if (loaded == null) {
      var chosen = System.getProperty(LOCATION);
      loaded = chosen == null ? unpack() : load(Path.of(chosen));
    }
    return loaded;
  }

  /** Loads the library from the JAR for this platform. The system can load it only from a file. */
  private static NativeLibrary unpack() {
    var platform = platform();
    var resource = "META-INF/helm4j/" + platform + "/libhelm4j.so";
    try (var library = NativeLibrary.class.getClassLoader().getResourceAsStream(resource)) {
      if (library == null) {
        throw unavailable("no helm4j-natives JAR for " + platform + " at run time", null);
      }
      var file = Files.createTempFile("libhelm4j", ".so");
      try {
        Files.copy(library, file, StandardCopyOption.REPLACE_EXISTING);
        return load(file);
      } finally {
        // A loaded library does not need its file any more.
        Files.delete(file);
      }
    } catch (IOException error) {
      throw unavailable("cannot unpack the native library to the temporary directory", error);
    }
  }

  private static NativeLibrary load(Path file) {
    try {
      return new NativeLibrary(SymbolLookup.libraryLookup(file, Arena.global()));
    } catch (IllegalArgumentException | IllegalCallerException | NoSuchElementException error) {
      throw unavailable("cannot load the native library from " + file, error);
    }
  }

  /** Returns the operating system and the processor, such as {@code linux-x86_64}. */
  private static String platform() {
    var system = System.getProperty("os.name").toLowerCase(Locale.ROOT);
    var processor = System.getProperty("os.arch");
    return system + "-" + (processor.equals("amd64") ? "x86_64" : processor);
  }

  private static HelmException unavailable(String message, @Nullable Exception cause) {
    return new HelmException(Reason.RUNTIME_UNAVAILABLE, "client.create", message, null, cause);
  }

  /** Runs an operation and returns its JSON response. The caller chooses the number of the call. */
  String call(long number, String operation, String request) {
    try (var arena = Arena.ofConfined()) {
      var response =
          (MemorySegment)
              call.invokeExact(number, arena.allocateFrom(operation), arena.allocateFrom(request));
      try {
        return response.reinterpret(Long.MAX_VALUE).getString(0);
      } finally {
        free.invokeExact(response);
      }
    } catch (Throwable error) {
      throw unexpected(error);
    }
  }

  /** Asks a running call to end early. It has no effect if the call is unknown or has ended. */
  void cancel(long number) {
    try {
      cancel.invokeExact(number);
    } catch (Throwable error) {
      throw unexpected(error);
    }
  }

  private static MethodHandle bind(SymbolLookup symbols, String name, FunctionDescriptor type) {
    return Linker.nativeLinker().downcallHandle(symbols.findOrThrow(name), type);
  }

  private static IllegalStateException unexpected(Throwable error) {
    return new IllegalStateException("Call to libhelm4j failed", error);
  }
}
