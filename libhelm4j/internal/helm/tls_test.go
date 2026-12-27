package helm

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTransportAppliesConfigBehindHelmWrappers(t *testing.T) {
	for _, debug := range []bool{false, true} {
		transport, err := TLS{InsecureSkipTLSVerification: true}.transport(debug)
		if err != nil {
			t.Fatalf("debug=%t: %v", debug, err)
		}

		server := httptest.NewTLSServer(http.NotFoundHandler())
		response, err := (&http.Client{Transport: transport}).Get(server.URL)
		if err != nil {
			t.Fatalf("debug=%t: expected the self-signed certificate to be accepted: %v", debug, err)
		}
		response.Body.Close()
		server.Close()
	}
}
