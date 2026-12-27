package helm

import (
	"bytes"
	"net/http"
	"reflect"
	"slices"

	"helm.sh/helm/v4/pkg/getter"
)

// Getters returns what Helm downloads files with. Unlike Helm's own ones, they
// close their connections. Those would stay open after each operation, for as long
// as the server allows, because Helm expects its process to end.
func (e *Env) Getters(options ...getter.Option) getter.Providers {
	providers := getter.All(e.Settings, options...)
	for i, provider := range providers {
		if provider.Provides("https") {
			providers[i].New = func(options ...getter.Option) (getter.Getter, error) {
				client, err := provider.New(options...)
				return closingGetter{client}, err
			}
		}
	}
	return providers
}

type closingGetter struct{ client getter.Getter }

func (g closingGetter) Get(url string, options ...getter.Option) (*bytes.Buffer, error) {
	// The client ignores the TLS options when it gets a transport, and only a client
	// can read them.
	reader, err := getter.NewHTTPGetter(options...)
	if err != nil {
		return nil, err
	}
	settings := reflect.ValueOf(reader).Elem().FieldByName("opts")
	tls, err := TLS{
		CertificateFile:             settings.FieldByName("certFile").String(),
		KeyFile:                     settings.FieldByName("keyFile").String(),
		CertificateAuthorityFile:    settings.FieldByName("caFile").String(),
		InsecureSkipTLSVerification: settings.FieldByName("insecureSkipVerifyTLS").Bool(),
	}.config()
	if err != nil {
		return nil, err
	}
	return g.client.Get(url, slices.Concat(options, []getter.Option{getter.WithTransport(&http.Transport{
		Proxy:              http.ProxyFromEnvironment,
		TLSClientConfig:    tls,
		DisableCompression: true,
		DisableKeepAlives:  true,
	})})...)
}
