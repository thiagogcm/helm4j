package dev.nthings.helm4j.runtime.ffm.internal;

import java.lang.reflect.Proxy;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.List;
import java.util.Map;
import java.util.function.Function;

import dev.nthings.helm4j.release.ListReleases;
import dev.nthings.helm4j.spi.HelmEngineConfig;

import org.junit.jupiter.api.Test;

import tools.jackson.databind.json.JsonMapper;

import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertTrue;

class NativeReleaseGatewayTest {

  @Test
  void everyRequestNamesTheKubeContextOfTheEngine() {
    var options = new ArrayList<String>();
    var bridge =
        bridge(arguments -> {
          options.add(new String((byte[]) arguments.getLast(), StandardCharsets.UTF_8));
          return "{}";
        });

    for (var context : new String[] {"staging", null}) {
      new NativeHelmEngine(bridge, JsonMapper.shared(), new HelmEngineConfig(context, Map.of()))
          .releases()
          .list(ListReleases.builder().build());
    }

    assertTrue(options.getFirst().contains("\"kubeContext\":\"staging\""), options::getFirst);
    assertFalse(options.getLast().contains("kubeContext"), options::getLast);
  }

  private static HelmBridge bridge(Function<List<Object>, String> call) {
    return (HelmBridge)
        Proxy.newProxyInstance(
            HelmBridge.class.getClassLoader(),
            new Class<?>[] {HelmBridge.class},
            (_, _, arguments) ->
                call.apply(Arrays.asList(arguments)).getBytes(StandardCharsets.UTF_8));
  }
}
