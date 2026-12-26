package dev.nthings.helm4j.repository;

import java.util.function.Consumer;

import dev.nthings.helm4j.ListResult;

/**
 * Repositories namespace: add/update/list/remove Helm chart repositories. OCI registry login lives
 * on {@code helm.registries()}.
 */
public interface Repositories {

  default AddRepositoryReport add(Consumer<AddRepository.Builder> spec) {
    var request = AddRepository.builder();
    spec.accept(request);
    return add(request.build());
  }

  AddRepositoryReport add(AddRepository request);

  default ListResult<RepositoryUpdateEntry> update(Consumer<UpdateRepositories.Builder> spec) {
    var request = UpdateRepositories.builder();
    spec.accept(request);
    return update(request.build());
  }

  ListResult<RepositoryUpdateEntry> update(UpdateRepositories request);

  /** Lists the configured chart repositories. */
  ListResult<RepositorySummary> list();

  default ListResult<String> remove(Consumer<RemoveRepository.Builder> spec) {
    var request = RemoveRepository.builder();
    spec.accept(request);
    return remove(request.build());
  }

  ListResult<String> remove(RemoveRepository request);
}
