package dev.nthings.helm4j.internal;

import java.nio.file.Path;
import java.time.Duration;
import java.util.concurrent.TimeUnit;

import com.fasterxml.jackson.annotation.JsonAutoDetect.Visibility;
import com.fasterxml.jackson.annotation.JsonInclude.Include;

import tools.jackson.core.JsonGenerator;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.SerializationContext;
import tools.jackson.databind.json.JsonMapper;
import tools.jackson.databind.module.SimpleModule;
import tools.jackson.databind.ser.std.StdSerializer;

/** The JSON form of requests and results, which the Go side of the library shares. */
final class Json {

  private Json() {}

  /**
   * Creates a mapper that writes the fields of an options object under their own names, and leaves
   * out the ones without a value. A field that only one side knows is an error.
   */
  static JsonMapper mapper() {
    var types =
        new SimpleModule()
            .addSerializer(new DurationSerializer())
            .addSerializer(new PathSerializer());
    return JsonMapper.builder()
        .addModule(types)
        .changeDefaultVisibility(visibility ->
            visibility
                .withFieldVisibility(Visibility.ANY)
                .withGetterVisibility(Visibility.NONE)
                .withIsGetterVisibility(Visibility.NONE))
        .changeDefaultPropertyInclusion(inclusion -> inclusion.withValueInclusion(Include.NON_NULL))
        .enable(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES)
        .build();
  }

  /** Writes a duration like Go does. A longer one than Go can hold becomes the longest. */
  private static final class DurationSerializer extends StdSerializer<Duration> {

    DurationSerializer() {
      super(Duration.class);
    }

    @Override
    public void serialize(Duration value, JsonGenerator json, SerializationContext context) {
      json.writeString(TimeUnit.NANOSECONDS.convert(value) + "ns");
    }
  }

  /** Writes a plain path instead of the default URI. */
  private static final class PathSerializer extends StdSerializer<Path> {

    PathSerializer() {
      super(Path.class);
    }

    @Override
    public void serialize(Path value, JsonGenerator json, SerializationContext context) {
      json.writeString(value.toString());
    }
  }
}
