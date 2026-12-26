package dev.nthings.helm4j.internal;

import java.lang.System.Logger;
import java.lang.System.Logger.Level;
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

  private final NativeLibrary library;
  private final JsonMapper json = JsonMapper.shared();
  private final Map<String, Object> client;

  /**
   * @param client the settings that go along with every operation
   */
  HelmCalls(NativeLibrary library, Map<String, Object> client) {
    this.library = library;
    this.client = client;
  }

  /**
   * Runs an operation and decodes its result.
   *
   * @throws HelmException if the operation fails
   */
  <T> T call(String operation, Map<String, Object> options, Class<T> type) {
    var request =
        Map.of("client", client, "debug", log.isLoggable(Level.DEBUG), "options", options);
    var number = ThreadLocalRandom.current().nextLong();
    var document = json.writeValueAsString(request);
    var response = await(number, THREADS.submit(() -> library.call(number, operation, document)));
    try {
      return decode(operation, json.readTree(response), type);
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

  private <T> T decode(String operation, JsonNode response, Class<T> type) {
    var failure = response.get("failure");
    for (var line : response.path("log")) {
      // The exception already reports a failure, so its log lines are only details.
      var level = failure == null ? level(line.path("level").asString()) : Level.DEBUG;
      log.log(level, "{0}: {1}", operation, line.path("message").asString());
    }
    if (failure == null) {
      return json.treeToValue(response.get("result"), type);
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

  private @Nullable Release release(@Nullable JsonNode release) {
    return release == null
        ? null
        : json.treeToValue(release, NativeReleasePayload.class).toRelease();
  }
}
