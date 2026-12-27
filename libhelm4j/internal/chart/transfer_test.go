package chart

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/thiagogcm/libhelm4j/internal/helm"
	"github.com/thiagogcm/libhelm4j/internal/helmtest"
)

func TestPullReturnsThePathOfTheChart(t *testing.T) {
	helmtest.UseFiles(t)
	server := httptest.NewServer(http.FileServer(http.Dir(filepath.Dir(archive(t)))))
	t.Cleanup(server.Close)
	request := PullRequest{
		Chart:     helm.Chart{Reference: server.URL + "/app-1.0.0.tgz"},
		Directory: filepath.Join(t.TempDir(), "new"),
	}

	for unpack, name := range map[bool]string{false: "app-1.0.0.tgz", true: "app"} {
		request.Options.Unpack = unpack
		path, err := Pull(t.Context(), helmtest.Env(), request)
		if err != nil {
			t.Fatalf("pull with unpack=%t: %v", unpack, err)
		}
		if want := filepath.Join(request.Directory, name); path != want {
			t.Errorf("path with unpack=%t = %q, want %q", unpack, path, want)
		}
		if got := inspect(t, path).Metadata.Name; got != "app" {
			t.Errorf("name of the chart with unpack=%t = %q", unpack, got)
		}
	}
	if entries, err := os.ReadDir(request.Directory); err != nil || len(entries) != 2 {
		t.Errorf("expected only the archive and the directory, got %v (err=%v)", entries, err)
	}
}

func TestPushReturnsReferenceOfTheChart(t *testing.T) {
	helmtest.UseFiles(t)
	server := httptest.NewServer(&fakeRegistry{content: map[string][]byte{}, types: map[string]string{}})
	t.Cleanup(server.Close)
	directory := "oci://" + strings.TrimPrefix(server.URL, "http://") + "/charts"
	credentials := helm.Credentials{Username: "robot", Password: "s3cret"}
	tls := helm.TLS{PlainHTTP: true}

	pushed, err := Push(t.Context(), helmtest.Env(), PushRequest{
		Archive:  archive(t),
		Registry: directory,
		Options:  PushOptions{credentials, tls},
	})
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	for _, reference := range []string{pushed.Reference, directory + "/app@" + pushed.Digest} {
		details, err := Inspect(t.Context(), helmtest.Env(), InspectRequest{
			helm.Chart{Reference: reference, Options: helm.ChartOptions{Credentials: credentials, TLS: tls}},
		})
		if err != nil {
			t.Fatalf("inspect %s: %v", reference, err)
		}
		if details.Metadata.Name != "app" {
			t.Errorf("name of the chart at %s = %q", reference, details.Metadata.Name)
		}
	}
}

// fakeRegistry is an OCI registry with a login.
type fakeRegistry struct {
	mu sync.Mutex
	// content and types hold blobs and manifests by the path of their address.
	content map[string][]byte
	types   map[string]string
}

func (s *fakeRegistry) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if username, password, _ := r.BasicAuth(); username != "robot" || password != "s3cret" {
		w.Header().Set("WWW-Authenticate", `Basic realm="test"`)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch r.Method {
	case http.MethodPost: // Asks where to upload a blob.
		w.Header().Set("Location", path.Clean(r.URL.Path))
		w.WriteHeader(http.StatusAccepted)
	case http.MethodPut:
		body, _ := io.ReadAll(r.Body)
		digest := fmt.Sprintf("sha256:%x", sha256.Sum256(body))
		for _, address := range []string{r.URL.Path, path.Join(r.URL.Path, "..", digest)} {
			s.content[address], s.types[address] = body, r.Header.Get("Content-Type")
		}
		w.WriteHeader(http.StatusCreated)
	default:
		body, ok := s.content[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", s.types[r.URL.Path])
		w.Header().Set("Docker-Content-Digest", fmt.Sprintf("sha256:%x", sha256.Sum256(body)))
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
	}
}

// archive returns the path of a packaged chart.
func archive(t *testing.T) string {
	t.Helper()
	path, err := Package(t.Context(), helmtest.Env(), PackageRequest{
		Directory: helmtest.Chart(t, "app", nil),
		Options:   PackageOptions{Destination: t.TempDir()},
	})
	if err != nil {
		t.Fatalf("package: %v", err)
	}
	return path
}
