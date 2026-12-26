package dev.nthings.helm4j.runtime.ffm.internal;

import java.io.IOException;
import java.lang.foreign.AddressLayout;
import java.lang.foreign.FunctionDescriptor;
import java.lang.foreign.MemoryLayout;
import java.util.Arrays;
import java.util.Set;
import java.util.stream.Collectors;
import java.util.stream.Stream;

import dev.nthings.helm4j.jextract.libhelm4j_h;

import org.junit.jupiter.api.BeforeAll;
import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;

import tools.jackson.databind.JsonNode;
import tools.jackson.databind.json.JsonMapper;

import static org.junit.jupiter.api.Assertions.assertEquals;

/**
 * Keeps the GraalVM metadata that this module publishes in step with the code it describes. A
 * missing entry compiles and passes on the JVM, and fails only inside a consumer's native image.
 */
@DisplayName("GraalVM reachability metadata")
class ReachabilityMetadataTest {

  private static final String METADATA =
      "/META-INF/native-image/dev.nthings.helm4j/helm4j-runtime-native/reachability-metadata.json";

  private static JsonNode metadata;

  @BeforeAll
  static void readMetadata() throws IOException {
    try (var stream = ReachabilityMetadataTest.class.getResourceAsStream(METADATA)) {
      metadata = JsonMapper.shared().readTree(stream);
    }
  }

  @Test
  void registersEveryJsonPayload() {
    var payloads =
        Stream.concat(
                Stream.of(HookPayload.class, NativeReleasePayload.class),
                Stream.of(
                        NativeChartGateway.class,
                        NativeRegistryGateway.class,
                        NativeReleaseGateway.class,
                        NativeRepositoryGateway.class,
                        NativeSystemGateway.class)
                    .flatMap(gateway -> Arrays.stream(gateway.getDeclaredClasses()))
                    .filter(Class::isRecord))
            .map(Class::getName)
            .collect(Collectors.toSet());

    var registered =
        metadata
            .get("reflection")
            .valueStream()
            .filter(entry -> entry.path("allDeclaredConstructors").asBoolean())
            .map(entry -> entry.get("type").asString())
            .collect(Collectors.toSet());

    assertEquals(payloads, registered);
  }

  @Test
  void registersEveryDowncall() {
    NativeLibraryAssumption.assumeAvailable();

    var registered =
        metadata
            .get("foreign")
            .get("downcalls")
            .valueStream()
            .map(entry ->
                entry.get("returnType").asString()
                    + entry.get("parameterTypes").valueStream().map(JsonNode::asString).toList())
            .collect(Collectors.toSet());

    assertEquals(bindingSignatures(), registered);
  }

  private static Set<String> bindingSignatures() {
    return Arrays.stream(libhelm4j_h.class.getDeclaredMethods())
        .filter(method -> method.getReturnType() == FunctionDescriptor.class)
        .map(method -> {
          try {
            return signature((FunctionDescriptor) method.invoke(null));
          } catch (ReflectiveOperationException error) {
            throw new AssertionError("Cannot read " + method, error);
          }
        })
        .collect(Collectors.toSet());
  }

  private static String signature(FunctionDescriptor descriptor) {
    return descriptor.returnLayout().map(ReachabilityMetadataTest::typeName).orElse("void")
        + descriptor.argumentLayouts().stream().map(ReachabilityMetadataTest::typeName).toList();
  }

  private static String typeName(MemoryLayout layout) {
    return layout instanceof AddressLayout ? "void*" : layout.toString();
  }
}
