package dev.nthings.helm4j.runtime.ffm.internal;

import java.util.List;

import dev.nthings.helm4j.release.HookInfo;

/** The JSON form of a hook. */
record HookPayload(String name, String kind, String path, List<String> events, int weight) {

  HookInfo toHook() {
    return new HookInfo(name, kind, path, events, weight);
  }
}
