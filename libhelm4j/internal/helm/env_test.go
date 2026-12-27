package helm

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWarningsOfTheClusterAreLoggedOnce(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Warning", `299 - "would violate PodSecurity"`)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"major": "1", "minor": "38", "gitVersion": "v1.38.0"}`)
	}))
	t.Cleanup(server.Close)

	var log bytes.Buffer
	env := New(ClientOptions{Cluster: &Cluster{Server: server.URL}}, slog.NewTextHandler(&log, nil))
	if err := env.Connect(t.Context(), "default"); err != nil {
		t.Fatalf("connect: %v", err)
	}
	for range 2 {
		if err := env.Config.KubeClient.IsReachable(); err != nil {
			t.Fatalf("reach the cluster: %v", err)
		}
	}
	if got := strings.Count(log.String(), "would violate PodSecurity"); got != 1 {
		t.Errorf("the warning is in the log %d times, want 1: %s", got, &log)
	}
}
