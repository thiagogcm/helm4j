package dev.nthings.helm4j.runtime.ffm.internal;

import java.util.List;
import java.util.Map;
import java.util.Objects;

import dev.nthings.helm4j.model.ListResult;
import dev.nthings.helm4j.repository.AddRepository;
import dev.nthings.helm4j.repository.AddRepositoryReport;
import dev.nthings.helm4j.repository.RemoveRepository;
import dev.nthings.helm4j.repository.RepositorySummary;
import dev.nthings.helm4j.repository.RepositoryUpdateEntry;
import dev.nthings.helm4j.repository.UpdateRepositories;
import dev.nthings.helm4j.spi.RepositoryGateway;

/** Manages the chart repositories of a client. */
record NativeRepositoryGateway(HelmCalls calls) implements RepositoryGateway {

  @Override
  public AddRepositoryReport add(AddRepository request) {
    Objects.requireNonNull(request.name(), "name");
    Objects.requireNonNull(request.url(), "url");
    var response =
        calls.call("repository.add", NativeOptions.repoAdd(request), RepositoryPayload.class);
    return new AddRepositoryReport(response.name(), response.url());
  }

  @Override
  public ListResult<RepositoryUpdateEntry> update(UpdateRepositories request) {
    var response =
        calls.call("repository.update", NativeOptions.repoUpdate(request), UpdatePayload.class);
    return ListResult.of(
        response.repositories().stream()
            .map(entry -> new RepositoryUpdateEntry(entry.name(), entry.status()))
            .toList());
  }

  @Override
  public ListResult<RepositorySummary> list() {
    var response = calls.call("repository.list", Map.of(), ListPayload.class);
    return ListResult.of(
        response.repositories().stream()
            .map(entry -> new RepositorySummary(entry.name(), entry.url()))
            .toList());
  }

  @Override
  public ListResult<String> remove(RemoveRepository request) {
    var response =
        calls.call("repository.remove", NativeOptions.repoRemove(request), RemovePayload.class);
    return ListResult.of(response.removed());
  }

  private record RepositoryPayload(String name, String url) {}

  private record UpdatePayload(List<UpdateEntryPayload> repositories) {}

  private record UpdateEntryPayload(String name, String status) {}

  private record ListPayload(List<RepositoryPayload> repositories) {}

  private record RemovePayload(List<String> removed) {}
}
