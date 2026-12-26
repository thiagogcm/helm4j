package dev.nthings.helm4j.runtime.ffm.internal;

import java.io.File;
import java.lang.foreign.Arena;
import java.lang.foreign.FunctionDescriptor;
import java.lang.foreign.Linker;
import java.lang.foreign.MemorySegment;
import java.lang.foreign.SymbolLookup;
import java.lang.invoke.MethodHandle;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.NoSuchElementException;

import dev.nthings.helm4j.errors.HelmException;
import dev.nthings.helm4j.errors.HelmException.Reason;

import org.jspecify.annotations.Nullable;

import static java.lang.foreign.ValueLayout.ADDRESS;
import static java.lang.foreign.ValueLayout.JAVA_LONG;

/**
 * The three functions of {@code libhelm4j}. The process loads the library once and keeps it,
 * because the Go runtime inside cannot be unloaded.
 */
final class NativeLibrary {

  private static final String FILE_NAME = System.mapLibraryName("helm4j");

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
      try {
        loaded = new NativeLibrary(find());
      } catch (IllegalArgumentException | IllegalCallerException | NoSuchElementException error) {
        var message =
            "cannot load "
                + FILE_NAME
                + "; set the system property helm4j.library.path to its location";
        throw new HelmException(Reason.RUNTIME_UNAVAILABLE, "client.create", message, null, error);
      }
    }
    return loaded;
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

  private static SymbolLookup find() {
    for (var candidate : candidates()) {
      if (Files.isRegularFile(candidate)) {
        return SymbolLookup.libraryLookup(candidate, Arena.global());
      }
    }
    // The loader of the operating system searches its own path, such as LD_LIBRARY_PATH.
    return SymbolLookup.libraryLookup(FILE_NAME, Arena.global());
  }

  private static List<Path> candidates() {
    var candidates = new ArrayList<Path>();
    var chosen = System.getProperty("helm4j.library.path");
    if (chosen != null) {
      candidates.add(Path.of(chosen));
      candidates.add(Path.of(chosen, FILE_NAME));
    }
    candidates.add(Path.of("libhelm4j", FILE_NAME));
    for (var directory : System.getProperty("java.library.path", "").split(File.pathSeparator)) {
      candidates.add(Path.of(directory, FILE_NAME));
    }
    return candidates;
  }

  private static MethodHandle bind(SymbolLookup symbols, String name, FunctionDescriptor type) {
    return Linker.nativeLinker().downcallHandle(symbols.findOrThrow(name), type);
  }

  private static IllegalStateException unexpected(Throwable error) {
    return new IllegalStateException("Call to " + FILE_NAME + " failed", error);
  }
}
