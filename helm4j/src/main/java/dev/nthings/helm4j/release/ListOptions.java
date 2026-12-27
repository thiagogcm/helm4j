package dev.nthings.helm4j.release;

import java.util.List;
import java.util.Objects;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Releases#list}. */
public final class ListOptions {

  private boolean allNamespaces;
  private @Nullable String filter;
  private List<ReleaseStatus> status = List.of();
  private @Nullable String selector;
  private int limit;
  private int offset;
  private boolean sortByDate;
  private boolean reverse;

  /** Lists the releases of every namespace. */
  public ListOptions allNamespaces() {
    allNamespaces = true;
    return this;
  }

  /** Selects releases whose name contains a match for a regular expression. */
  public ListOptions filter(String regularExpression) {
    filter = ModelSupport.requireNonBlank(regularExpression, "regularExpression");
    return this;
  }

  /** Selects releases in one of these states. */
  public ListOptions status(ReleaseStatus... status) {
    this.status = List.of(status);
    return this;
  }

  /** Selects releases by their labels, such as {@code team=web,tier!=test}. */
  public ListOptions selector(String labels) {
    selector = ModelSupport.requireNonBlank(labels, "labels");
    return this;
  }

  /** Limits the number of releases. */
  public ListOptions limit(int releases) {
    limit = ModelSupport.requirePositive(releases, "releases");
    return this;
  }

  /** Skips the first releases. */
  public ListOptions offset(int releases) {
    offset = Objects.checkIndex(releases, Integer.MAX_VALUE);
    return this;
  }

  /** Sorts the latest change first. By default, the result is in the order of the names. */
  public ListOptions sortByDate() {
    sortByDate = true;
    return this;
  }

  /** Reverses the order. */
  public ListOptions reverse() {
    reverse = true;
    return this;
  }
}
