package dev.nthings.helm4j.internal;

import java.lang.System.Logger;
import java.lang.System.Logger.Level;
import java.util.List;
import java.util.Map;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.ThreadLocalRandom;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.TimeoutException;

import dev.nthings.helm4j.HelmException;
import dev.nthings.helm4j.HelmException.Reason;
import dev.nthings.helm4j.release.Release;

import org.jspecify.annotations.Nullable;

import tools.jackson.core.JacksonException;
import tools.jackson.databind.JavaType;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

/** Runs the operations of the native library with the settings of one client. */
final class HelmCalls {

  private static final Logger log = System.getLogger("dev.nthings.helm4j");

  /**
   * A native call occupies its thread until Helm is done, and with it the carrier of a virtual
   * thread. Each call therefore gets a platform thread, and the caller waits for that.
   */
  private static final ExecutorService THREADS =
      Executors.newThreadPerTaskExecutor(Thread.ofPlatform().name("helm4j-", 0).daemon().factory());

  private static final long CANCEL_INTERVAL_MILLIS = 100;

  private static final JsonMapper JSON = Json.mapper();

  private final NativeLibrary library;
  private final Map<String, Object> client;

  /**
   * @param client the settings that go along with every operation
   */
  HelmCalls(NativeLibrary library, Map<String, Object> client) {
    this.library = library;
    this.client = client;
  }

  /**
   * Runs an operation that has no result.
   *
   * @throws HelmException if the operation fails
   */
  void run(String operation, Map<String, Object> request) {
    call(operation, request, Void.class);
  }

  /**
   * Runs an operation and decodes its result, which may be {@code null}.
   *
   * @throws HelmException if the operation fails
   */
  <T> T call(String operation, Map<String, Object> request, Class<T> type) {
    return call(operation, request, JSON.constructType(type));
  }

  /**
   * Runs an operation and decodes its result, a list.
   *
   * @throws HelmException if the operation fails
   */
  <T> List<T> list(String operation, Map<String, Object> request, Class<T> type) {
    var listType = JSON.getTypeFactory().constructCollectionType(List.class, type);
    return List.copyOf(this.<List<T>>call(operation, request, listType));
  }

  /**
   * Runs an operation and decodes its result, a map of values.
   *
   * @throws HelmException if the operation fails
   */
  Map<String, @Nullable Object> values(String operation, Map<String, Object> request) {
    var type = JSON.getTypeFactory().constructMapType(Map.class, String.class, Object.class);
    return ModelSupport.immutableValues(
        this.<Map<String, @Nullable Object>>call(operation, request, type));
  }

  private <T> T call(String operation, Map<String, Object> request, JavaType type) {
    var envelope =
        Map.of("client", client, "debug", log.isLoggable(Level.DEBUG), "request", request);
    var number = ThreadLocalRandom.current().nextLong();
    var document = JSON.writeValueAsString(envelope);
    var response = await(number, THREADS.submit(() -> library.call(number, operation, document)));
    try {
      return decode(operation, JSON.readTree(response), type);
    } catch (JacksonException error) {
      throw new HelmException(Reason.OTHER, operation, "unexpected response", null, error);
    }
  }

  /**
   * Waits for the response of a call. An interrupt cancels the call, but the wait goes on, because
   * Helm still records the outcome in the cluster.
   */
  private String await(long number, Future<String> response) {
    var interrupted = false;
    try {
      while (true) {
        try {
          return interrupted
              ? response.get(CANCEL_INTERVAL_MILLIS, TimeUnit.MILLISECONDS)
              : response.get();
        } catch (InterruptedException _) {
          interrupted = true;
          library.cancel(number);
        } catch (TimeoutException _) {
          // An earlier request to cancel may have come before the start of the call.
          library.cancel(number);
        }
      }
    } catch (ExecutionException error) {
      throw new IllegalStateException(error.getCause());
    } finally {
      if (interrupted) {
        Thread.currentThread().interrupt();
      }
    }
  }

  private static <T> T decode(String operation, JsonNode response, JavaType type) {
    var failure = response.get("failure");
    for (var line : response.path("log")) {
      // The exception already reports a failure, so its log lines are only details.
      var level = failure == null ? level(line.path("level").asString()) : Level.DEBUG;
      log.log(level, "{0}: {1}", operation, line.path("message").asString());
    }
    if (failure == null) {
      var result = response.get("result");
      return result == null ? null : JSON.treeToValue(result, type);
    }
    throw new HelmException(
        Reason.valueOf(failure.get("reason").asString()),
        operation,
        failure.get("message").asString(),
        release(failure.get("release")),
        null);
  }

  /** Converts a level of Go, which has the shorter name for one of them. */
  private static Level level(String name) {
    return name.equals("WARN") ? Level.WARNING : Level.valueOf(name);
  }

  private static @Nullable Release release(@Nullable JsonNode release) {
    return release == null ? null : JSON.treeToValue(release, Release.class);
  }
}
