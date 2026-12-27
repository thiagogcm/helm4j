package dev.nthings.helm4j.chart;

import java.nio.file.Path;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/** The options of {@link Charts#packageChart}. */
public final class PackageOptions {

  private @Nullable String version;
  private @Nullable String appVersion;
  private @Nullable Path destination;
  private boolean updateDependencies;
  private @Nullable String signingKey;
  private @Nullable Path keyring;
  private @Nullable Path passphraseFile;

  /** Replaces the version of the chart. */
  public PackageOptions version(String version) {
    this.version = ModelSupport.requireNonBlank(version, "version");
    return this;
  }

  /** Replaces the version of the application that the chart installs. */
  public PackageOptions appVersion(String appVersion) {
    this.appVersion = ModelSupport.requireNonBlank(appVersion, "appVersion");
    return this;
  }

  /** Writes the archive to this directory. The default is the working directory. */
  public PackageOptions destination(Path directory) {
    destination = ModelSupport.absolute(directory, "directory");
    return this;
  }

  /**
   * Updates the dependencies of the chart first. {@link Charts#updateDependencies} does the same
   * with more options.
   */
  public PackageOptions updateDependencies() {
    updateDependencies = true;
    return this;
  }

  /**
   * Signs the chart, which adds a provenance file next to the archive.
   *
   * @param key the name of a private key without a passphrase
   * @param keyring the GnuPG keyring that holds the key
   */
  public PackageOptions sign(String key, Path keyring) {
    signingKey = ModelSupport.requireNonBlank(key, "key");
    this.keyring = ModelSupport.absolute(keyring, "keyring");
    return this;
  }

  /**
   * Signs the chart, which adds a provenance file next to the archive.
   *
   * @param key the name of a private key
   * @param keyring the GnuPG keyring that holds the key
   * @param passphraseFile a file with the passphrase of the key in its first line
   */
  public PackageOptions sign(String key, Path keyring, Path passphraseFile) {
    this.passphraseFile = ModelSupport.absolute(passphraseFile, "passphraseFile");
    return sign(key, keyring);
  }
}
