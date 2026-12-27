package helm

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"helm.sh/helm/v4/pkg/downloader"
	"helm.sh/helm/v4/pkg/getter"
	"helm.sh/helm/v4/pkg/registry"
	"helm.sh/helm/v4/pkg/repo/v1"
)

// DownloadChart saves the archive of a chart in directory and returns its path.
// With the option Verify, it also saves the provenance file.
func (e *Env) DownloadChart(c Chart, directory string) (string, error) {
	if c.isLocal() {
		return "", fmt.Errorf("%s is not a chart in a repository or registry", c.Reference)
	}
	client, reference, version, err := e.downloader(c)
	if err != nil {
		return "", err
	}
	archive, _, err := client.DownloadTo(reference, version, directory)
	return archive, err
}

// fetchChart returns the path of a chart on disk. It downloads any other chart to
// the cache.
func (e *Env) fetchChart(c Chart) (string, error) {
	if c.isLocal() {
		if c.Options.Verify {
			_, err := downloader.VerifyChart(c.Reference, c.Reference+".prov", VerificationKeyring(c.Options.Keyring))
			return c.Reference, err
		}
		return c.Reference, nil
	}
	client, reference, version, err := e.downloader(c)
	if err != nil {
		return "", err
	}
	archive, _, err := client.DownloadToCache(reference, version)
	return archive, err
}

// isLocal reports whether the reference is a path. Helm's actions also take a
// relative path, which any directory with the name of a repository would match.
func (c Chart) isLocal() bool { return filepath.IsAbs(c.Reference) }

// downloader returns a client that can download c, and the reference and version
// to give it. The credentials of c reach only the host that c names, unless
// PassCredentialsToAllHosts is set. Helm's own pull action sends them to any host
// that the index of a repository names.
func (e *Env) downloader(c Chart) (client *downloader.ChartDownloader, reference, version string, err error) {
	if err := e.ConnectChartRegistry(c); err != nil {
		return nil, "", "", err
	}
	reference, version = c.selection()
	credentials := c.Options.Credentials
	if repository := c.Options.RepositoryURL; repository != "" {
		address, err := e.findChart(c, version)
		if err != nil {
			return nil, "", "", err
		}
		if !c.Options.PassCredentialsToAllHosts && !sameHost(repository, address) {
			credentials = Credentials{}
		}
		reference, version = Chart{Reference: address}.selection()
	}

	tls := c.Options.TLS
	client = &downloader.ChartDownloader{
		Out:     printer{e.Log},
		Getters: e.Getters(),
		Options: []getter.Option{
			getter.WithBasicAuth(credentials.Username, credentials.Password),
			getter.WithPassCredentialsAll(c.Options.PassCredentialsToAllHosts),
			getter.WithTLSClientConfig(tls.CertificateFile, tls.KeyFile, tls.CertificateAuthorityFile),
			getter.WithInsecureSkipVerifyTLS(tls.InsecureSkipTLSVerification),
			getter.WithPlainHTTP(tls.PlainHTTP),
			getter.WithRegistryClient(e.Config.RegistryClient),
		},
		RegistryClient:   e.Config.RegistryClient,
		RepositoryConfig: e.Settings.RepositoryConfig,
		RepositoryCache:  e.Settings.RepositoryCache,
		ContentCache:     e.Settings.ContentCache,
	}
	if c.Options.Verify {
		client.Verify = downloader.VerifyAlways
		client.Keyring = VerificationKeyring(c.Options.Keyring)
	}
	return client, reference, version, nil
}

// selection returns the reference without its tag, and the version to request.
// A tag has "_" where the version has "+", and Helm compares it with a version
// without a conversion. A digest decides alone, like in other OCI clients.
func (c Chart) selection() (reference, version string) {
	reference, version = c.Reference, c.Options.Version
	if registry.IsOCI(reference) {
		directory, name := path.Split(reference)
		name, digest, pinned := strings.Cut(name, "@")
		name, tag, _ := strings.Cut(name, ":")
		tag = strings.ReplaceAll(tag, "_", "+")
		switch {
		case pinned:
			return directory + name + "@" + digest, ""
		case version == "" || version == tag:
			reference, version = directory+name, tag
		}
	}
	if version == "" && c.Options.IncludePreReleases {
		version = AnyVersion
	}
	return reference, version
}

// findChart returns the address of a chart in the repository at its RepositoryURL.
func (e *Env) findChart(c Chart, version string) (string, error) {
	repository, err := repo.NewChartRepository(&repo.Entry{
		URL:                   c.Options.RepositoryURL,
		Username:              c.Options.Credentials.Username,
		Password:              c.Options.Credentials.Password,
		PassCredentialsAll:    c.Options.PassCredentialsToAllHosts,
		CertFile:              c.Options.TLS.CertificateFile,
		KeyFile:               c.Options.TLS.KeyFile,
		CAFile:                c.Options.TLS.CertificateAuthorityFile,
		InsecureSkipTLSVerify: c.Options.TLS.InsecureSkipTLSVerification,
	}, e.Getters())
	if err != nil {
		return "", err
	}
	if repository.CachePath, err = os.MkdirTemp("", "helm4j-index-"); err != nil {
		return "", err
	}
	defer os.RemoveAll(repository.CachePath)

	file, err := repository.DownloadIndexFile()
	if err != nil {
		return "", fmt.Errorf("download the index of repository %s: %w", c.Options.RepositoryURL, err)
	}
	index, err := repo.LoadIndexFile(file)
	if err != nil {
		return "", err
	}
	found, err := index.Get(c.Reference, version)
	if err != nil {
		return "", fmt.Errorf("find chart %s in repository %s: %w", c.Reference, c.Options.RepositoryURL, err)
	}
	if len(found.URLs) == 0 {
		return "", fmt.Errorf("chart %s in repository %s has no address", c.Reference, c.Options.RepositoryURL)
	}
	return repo.ResolveReferenceURL(c.Options.RepositoryURL, found.URLs[0])
}

func sameHost(a, b string) bool {
	first, errA := url.Parse(a)
	second, errB := url.Parse(b)
	return errA == nil && errB == nil && first.Scheme == second.Scheme && first.Host == second.Host
}
