package dev.nthings.helm4j.internal.model;

import java.util.Arrays;
import java.util.List;

import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;

class ModelSupportTest {

  @Test
  void namesDropBlanksAndRepetitions() {
    assertEquals(
        List.of("b", "a"), ModelSupport.normalizeNames(Arrays.asList(" b ", null, "", "a", "b")));
  }
}
