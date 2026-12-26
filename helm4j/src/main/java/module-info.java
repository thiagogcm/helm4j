import org.jspecify.annotations.NullMarked;

/**
 * Helm for Java applications. {@link dev.nthings.helm4j.HelmClient} is the entry point.
 *
 * <p>Helm runs inside the Java process, through the native library {@code libhelm4j}. Start the
 * application with {@code --enable-native-access=dev.nthings.helm4j}.
 */
@NullMarked
module dev.nthings.helm4j {
  requires transitive org.jspecify;
  requires tools.jackson.core;
  requires tools.jackson.databind;

  exports dev.nthings.helm4j;
  exports dev.nthings.helm4j.chart;
  exports dev.nthings.helm4j.release;
  exports dev.nthings.helm4j.repository;

  // Jackson creates the records with the JSON results through reflection.
  opens dev.nthings.helm4j.internal to
      tools.jackson.databind;
}
