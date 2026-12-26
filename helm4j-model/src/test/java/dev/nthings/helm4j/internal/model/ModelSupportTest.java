package dev.nthings.helm4j.internal.model;

import java.util.Arrays;
import java.util.LinkedHashMap;
import java.util.List;

import org.jspecify.annotations.Nullable;
import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;

class ModelSupportTest {

  @Test
  void valuesKeepNullsAndOrder() {
    var values = new LinkedHashMap<String, @Nullable Object>();
    values.put("second", null);
    values.put("first", 1);

    var copy = ModelSupport.immutableValuesOrEmpty(values);
    values.put("third", 3);

    assertEquals("{second=null, first=1}", copy.toString());
    assertThrows(UnsupportedOperationException.class, () -> copy.put("fourth", 4));
  }

  @Test
  void namesDropBlanksAndRepetitions() {
    assertEquals(
        List.of("b", "a"), ModelSupport.normalizeNames(Arrays.asList(" b ", null, "", "a", "b")));
  }
}
