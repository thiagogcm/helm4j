package helmenv

import (
	"path"
	"strings"

	"helm.sh/helm/v4/pkg/action"
	"helm.sh/helm/v4/pkg/registry"
)

// AnyVersion is the version constraint that matches every version, including
// pre-releases. Helm skips pre-releases when it gets no constraint.
const AnyVersion = ">0.0.0-0"

// ChartPathOpts carries the chart-resolution flags that are common across
// install, upgrade, template, show, and pull operations. Embedding this
// struct in each operation's Options type promotes the fields for JSON
// marshalling and eliminates the repeated 12-line ChartPathOptions block.
type ChartPathOpts struct {
	Version               string `json:"version,omitempty"`
	RepoURL               string `json:"repo,omitempty"`
	Username              string `json:"username,omitempty"`
	Password              string `json:"password,omitempty"`
	PlainHTTP             bool   `json:"plainHttp,omitempty"`
	InsecureSkipTLSVerify bool   `json:"insecureSkipTlsVerify,omitempty"`
	Keyring               string `json:"keyring,omitempty"`
	CertFile              string `json:"certFile,omitempty"`
	KeyFile               string `json:"keyFile,omitempty"`
	CaFile                string `json:"caFile,omitempty"`
	PassCredentialsAll    bool   `json:"passCredentialsAll,omitempty"`
	Verify                bool   `json:"verify,omitempty"`
	// Devel makes pre-releases eligible when nothing else selects a version.
	Devel bool `json:"devel,omitempty"`
}

// ApplyTo copies the options for resolving chartRef into cpo. Devel becomes a
// version constraint, because Helm's actions ignore their own Devel field and
// leave that translation to the caller.
func (c ChartPathOpts) ApplyTo(cpo *action.ChartPathOptions, chartRef string) {
	cpo.Version = c.versionConstraint(chartRef)
	cpo.RepoURL = c.RepoURL
	cpo.Username = c.Username
	cpo.Password = c.Password
	cpo.PlainHTTP = c.PlainHTTP
	cpo.InsecureSkipTLSVerify = c.InsecureSkipTLSVerify
	cpo.Keyring = c.Keyring
	cpo.CertFile = c.CertFile
	cpo.KeyFile = c.KeyFile
	cpo.CaFile = c.CaFile
	cpo.PassCredentialsAll = c.PassCredentialsAll
	cpo.Verify = c.Verify
	if c.Verify {
		cpo.Keyring = VerificationKeyring(c.Keyring)
	}
}

// versionConstraint returns the version to request for chartRef. Devel applies
// only when neither Version nor chartRef selects one: Helm rejects a constraint
// that differs from the tag of an OCI reference.
func (c ChartPathOpts) versionConstraint(chartRef string) string {
	if c.Version == "" && c.Devel && !pinsVersion(chartRef) {
		return AnyVersion
	}
	return c.Version
}

// pinsVersion reports whether chartRef is an OCI reference with a tag or digest.
func pinsVersion(chartRef string) bool {
	return registry.IsOCI(chartRef) && strings.ContainsAny(path.Base(chartRef), ":@")
}

// registryOptions derives [RegistryOptions] from the authentication and
// transport fields of c, scoping the credentials to the registry named by the
// repository URL or chartRef.
func (c ChartPathOpts) registryOptions(chartRef string) (RegistryOptions, error) {
	host, err := credentialHost(c.RepoURL, chartRef)
	if err != nil {
		return RegistryOptions{}, err
	}
	return RegistryOptions{
		CertFile:              c.CertFile,
		KeyFile:               c.KeyFile,
		CaFile:                c.CaFile,
		InsecureSkipTLSVerify: c.InsecureSkipTLSVerify,
		PlainHTTP:             c.PlainHTTP,
		Username:              c.Username,
		Password:              c.Password,
		CredentialHost:        host,
		PassCredentialsAll:    c.PassCredentialsAll,
	}, nil
}
