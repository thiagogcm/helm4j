package dev.nthings.helm4j;

import java.nio.file.Path;

import dev.nthings.helm4j.internal.ModelSupport;

import org.jspecify.annotations.Nullable;

/**
 * How to connect to a chart repository or an OCI registry. Without an option, Helm uses HTTPS and
 * the certificate authorities of the system.
 */
public final class TlsOptions {

  private @Nullable Path certificateFile;
  private @Nullable Path keyFile;
  private @Nullable Path certificateAuthorityFile;
  private boolean insecureSkipTlsVerification;
  private boolean plainHttp;

  /** Authenticates with a client certificate and its private key, both PEM files. */
  public TlsOptions clientCertificate(Path certificateFile, Path keyFile) {
    this.certificateFile = ModelSupport.absolute(certificateFile, "certificateFile");
    this.keyFile = ModelSupport.absolute(keyFile, "keyFile");
    return this;
  }

  /** Trusts the certificate authorities in a PEM file instead of those of the system. */
  public TlsOptions certificateAuthorityFile(Path file) {
    certificateAuthorityFile = ModelSupport.absolute(file, "file");
    return this;
  }

  /** Accepts any certificate of the server. Use it only for tests. */
  public TlsOptions insecureSkipTlsVerification() {
    insecureSkipTlsVerification = true;
    return this;
  }

  /** Connects to an OCI registry without TLS. */
  public TlsOptions plainHttp() {
    plainHttp = true;
    return this;
  }
}
