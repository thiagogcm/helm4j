package dev.nthings.helm4j.internal;

import java.util.List;
import java.util.Map;
import java.util.function.Consumer;
import java.util.stream.Stream;

import dev.nthings.helm4j.repository.AddRepositoryOptions;
import dev.nthings.helm4j.repository.Repositories;
import dev.nthings.helm4j.repository.Repository;
import dev.nthings.helm4j.repository.RepositoryUpdate;

/** Manages the chart repositories of a client. */
record NativeRepositories(HelmCalls calls) implements Repositories {

  @Override
  public void add(String name, String url, Consumer<? super AddRepositoryOptions> options) {
    var request =
        Map.of(
            "name",
            ModelSupport.requireNonBlank(name, "name"),
            "url",
            ModelSupport.requireNonBlank(url, "url"),
            "options",
            ModelSupport.configure(new AddRepositoryOptions(), options));
    calls.run("repository.add", request);
  }

  @Override
  public List<Repository> list() {
    return calls.list("repository.list", Map.of(), Repository.class);
  }

  @Override
  public List<RepositoryUpdate> update(String... names) {
    return calls.list(
        "repository.update", Map.of("names", distinct(names)), RepositoryUpdate.class);
  }

  @Override
  public void remove(String... names) {
    if (names.length == 0) {
      throw new IllegalArgumentException("names must not be empty");
    }
    calls.run("repository.remove", Map.of("names", distinct(names)));
  }

  private static List<String> distinct(String... names) {
    return Stream.of(names)
        .map(name -> ModelSupport.requireNonBlank(name, "name"))
        .distinct()
        .toList();
  }
}
