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
	server := httptest.NewServer(http.FileServer(http.Dir(filepath.Dir(archive(t, helmtest.Chart(t, "app", nil))))))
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

func TestPullSendsCredentialsOnlyToTheRepository(t *testing.T) {
	content, err := os.ReadFile(archive(t, helmtest.Chart(t, "app", nil)))
	if err != nil {
		t.Fatal(err)
	}
	for toAllHosts, want := range map[bool]string{false: "", true: "robot"} {
		helmtest.UseFiles(t)
		var received string
		storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			received, _, _ = r.BasicAuth()
			w.Write(content)
		}))
		t.Cleanup(storage.Close)
		repository := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if username, _, _ := r.BasicAuth(); username != "robot" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			fmt.Fprintf(w, "apiVersion: v1\nentries: {app: [{apiVersion: v2, name: app, version: 1.0.0, urls: [%s/app-1.0.0.tgz]}]}\n", storage.URL)
		}))
		t.Cleanup(repository.Close)

		if _, err := Pull(t.Context(), helmtest.Env(), PullRequest{
			Chart: helm.Chart{Reference: "app", Options: helm.ChartOptions{
				RepositoryURL:             repository.URL,
				Credentials:               helm.Credentials{Username: "robot", Password: "s3cret"},
				PassCredentialsToAllHosts: toAllHosts,
			}},
			Directory: t.TempDir(),
		}); err != nil {
			t.Fatalf("pull: %v", err)
		}
		if received != want {
			t.Errorf("the other host received the user %q, want %q", received, want)
		}
	}
}

func TestInspectTakesNoDirectoryForARepository(t *testing.T) {
	helmtest.UseFiles(t)
	t.Chdir(t.TempDir())
	helmtest.WriteFile(t, "demo/app/Chart.yaml", "apiVersion: v2\nname: app\nversion: 1.0.0\n")
	if _, err := Inspect(t.Context(), helmtest.Env(), InspectRequest{helm.Chart{Reference: "demo/app"}}); err == nil {
		t.Error("expected an error for the unknown repository")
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
		Archive: archive(t, helmtest.Chart(t, "app", map[string]string{
			"Chart.yaml": "apiVersion: v2\nname: app\nversion: 1.0.0+build.5\n",
		})),
		Registry: directory,
		Options:  PushOptions{credentials, tls},
	})
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	options := helm.ChartOptions{Credentials: credentials, TLS: tls, IncludePreReleases: true}
	for _, reference := range []string{
		pushed.Reference,
		pushed.Reference + "@" + pushed.Digest,
		directory + "/app@" + pushed.Digest,
	} {
		details, err := Inspect(t.Context(), helmtest.Env(), InspectRequest{helm.Chart{Reference: reference, Options: options}})
		if err != nil {
			t.Fatalf("inspect %s: %v", reference, err)
		}
		if details.Metadata.Version != "1.0.0+build.5" {
			t.Errorf("version of the chart at %s = %q", reference, details.Metadata.Version)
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

// archive packages the chart in directory and returns the path of the archive.
func archive(t *testing.T, directory string) string {
	t.Helper()
	path, err := Package(t.Context(), helmtest.Env(), PackageRequest{directory, PackageOptions{Destination: t.TempDir()}})
	if err != nil {
		t.Fatalf("package: %v", err)
	}
	return path
}
