package chart

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"time"

	"github.com/thiagogcm/libhelm4j/internal/helm"
)

const (
	defaultHub    = "https://hub.helm.sh"
	hubSearchPath = "api/chartsvc/v1/charts/search"
	hubTimeout    = 30 * time.Second
)

// HubSearchOptions holds the options of [SearchHub].
type HubSearchOptions struct {
	// Endpoint is the address of another hub than Artifact Hub.
	Endpoint string `json:"endpoint"`
}

// HubSearchRequest holds the keyword of [SearchHub].
type HubSearchRequest struct {
	Keyword string           `json:"keyword"`
	Options HubSearchOptions `json:"options"`
}

// SearchHub searches the charts of a hub. Helm's client for this is internal.
func SearchHub(ctx context.Context, _ *helm.Env, request HubSearchRequest) ([]Summary, error) {
	hub, err := url.Parse(cmp.Or(request.Options.Endpoint, defaultHub))
	if err != nil {
		return nil, fmt.Errorf("parse hub endpoint: %w", err)
	}
	address := hub.JoinPath(hubSearchPath)
	address.RawQuery = url.Values{"q": {request.Keyword}}.Encode()

	ctx, cancel := context.WithTimeout(ctx, hubTimeout)
	defer cancel()
	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return nil, err
	}
	httpRequest.Header.Set("User-Agent", "libhelm4j")
	httpResponse, err := http.DefaultClient.Do(httpRequest)
	if err != nil {
		return nil, fmt.Errorf("search hub: %w", err)
	}
	defer httpResponse.Body.Close()
	if httpResponse.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search hub: %s returned %s", address, httpResponse.Status)
	}
	var found hubResponse
	if err := json.UnmarshalRead(httpResponse.Body, &found); err != nil {
		return nil, fmt.Errorf("decode the response of the hub: %w", err)
	}

	summaries := make([]Summary, len(found.Data))
	for i, chart := range found.Data {
		latest := chart.Relationships.LatestChartVersion.Data
		summaries[i] = Summary{
			// Artifact Hub sends the name only as a part of the ID, "repository/chart".
			Name:           path.Base(chart.ID),
			Version:        latest.Version,
			AppVersion:     latest.AppVersion,
			Description:    chart.Attributes.Description,
			RepositoryName: chart.Attributes.Repo.Name,
			RepositoryURL:  chart.Attributes.Repo.URL,
			// Only Artifact Hub sends the address of the page.
			HubURL: cmp.Or(chart.ArtifactHub.PackageURL, hub.JoinPath("charts", chart.ID).String()),
		}
	}
	return summaries, nil
}

type hubResponse struct {
	Data []struct {
		ID          string `json:"id"`
		ArtifactHub struct {
			PackageURL string `json:"packageUrl"`
		} `json:"artifactHub"`
		Attributes struct {
			Description string `json:"description"`
			Repo        struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"repo"`
		} `json:"attributes"`
		Relationships struct {
			LatestChartVersion struct {
				Data struct {
					Version    string `json:"version"`
					AppVersion string `json:"app_version"`
				} `json:"data"`
			} `json:"latestChartVersion"`
		} `json:"relationships"`
	} `json:"data"`
}
