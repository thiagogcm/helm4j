package dev.nthings.helm4j.release;

import java.util.List;

/**
 * A resource that Helm creates at certain events of a release.
 *
 * @param kind the Kubernetes kind, such as {@code Job}
 * @param path the template in the chart
 * @param weight the order among the hooks of an event, lowest first
 */
public record Hook(
    String name, String kind, String path, String manifest, List<HookEvent> events, int weight) {

  public Hook {
    events = List.copyOf(events);
  }
}
