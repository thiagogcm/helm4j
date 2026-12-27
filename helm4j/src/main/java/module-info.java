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
  requires com.fasterxml.jackson.annotation;
  requires tools.jackson.core;
  requires tools.jackson.databind;

  exports dev.nthings.helm4j;
  exports dev.nthings.helm4j.chart;
  exports dev.nthings.helm4j.release;
  exports dev.nthings.helm4j.repository;

  // Jackson reads the fields of the options and creates the results through reflection.
  opens dev.nthings.helm4j to
      tools.jackson.databind;
  opens dev.nthings.helm4j.chart to
      tools.jackson.databind;
  opens dev.nthings.helm4j.internal to
      tools.jackson.databind;
  opens dev.nthings.helm4j.release to
      tools.jackson.databind;
  opens dev.nthings.helm4j.repository to
      tools.jackson.databind;
}
