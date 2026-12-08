package discovery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/xraph/farp"
)

const fiveGiB = int64(5) << 30

func uploadRoutes() []farp.RouteDescriptor {
	return []farp.RouteDescriptor{
		{Path: "/api/v1/blobs/files", Methods: []string{"POST"}, Protocol: "rest", Timeout: "2h0m0s", MaxBodySize: fiveGiB},
		{Path: "/api/v1/blobs/files", Methods: []string{"GET"}, Protocol: "rest"},
	}
}

// fetchServedManifest starts a ServiceNode and GETs /_farp/manifest from its
// handler, which is what a gateway reads after a push registration.
func fetchServedManifest(t *testing.T, config ServiceNodeConfig) farp.SchemaManifest {
	t.Helper()

	push := NewPushHandler(time.Minute)
	t.Cleanup(func() { _ = push.Close() })

	config.ServiceName = "files"
	config.ServiceVersion = "v1.0.0"
	config.InstanceID = "files-1"
	config.Address = "127.0.0.1:8080"
	config.Discovery = push

	node, err := NewServiceNode(config)
	if err != nil {
		t.Fatalf("NewServiceNode() error = %v", err)
	}

	if err := node.Start(context.Background()); err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	t.Cleanup(func() { _ = node.Stop(context.Background()) })

	srv := httptest.NewServer(node.HTTPHandler())
	t.Cleanup(srv.Close)

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL+"/_farp/manifest", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}

	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("GET /_farp/manifest: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /_farp/manifest status = %d", resp.StatusCode)
	}

	var manifest farp.SchemaManifest
	if err := json.NewDecoder(resp.Body).Decode(&manifest); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}

	return manifest
}

func TestServiceNode_servesRouteTable(t *testing.T) {
	tests := []struct {
		name   string
		config ServiceNodeConfig
	}{
		{name: "RouteTable", config: ServiceNodeConfig{RouteTable: uploadRoutes()}},
		{name: "descriptors passed as Routes", config: ServiceNodeConfig{Routes: uploadRoutes()}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest := fetchServedManifest(t, tt.config)

			if len(manifest.RouteTable) != 2 {
				t.Fatalf("route_table has %d entries, want 2: %+v", len(manifest.RouteTable), manifest.RouteTable)
			}

			upload := manifest.RouteTable[0]
			if upload.Methods[0] != "POST" || upload.MaxBodySize != fiveGiB || upload.Timeout != "2h0m0s" {
				t.Errorf("upload route = %+v, want POST with max_body_size %d and timeout 2h0m0s", upload, fiveGiB)
			}

			list := manifest.RouteTable[1]
			if list.MaxBodySize != 0 || list.Timeout != "" {
				t.Errorf("list route = %+v, want no limits", list)
			}

			want, err := farp.CalculateRoutesChecksum(&manifest)
			if err != nil {
				t.Fatalf("CalculateRoutesChecksum() error = %v", err)
			}

			if manifest.RoutesChecksum != want {
				t.Errorf("routes_checksum = %q, want %q (computed over the served route_table)", manifest.RoutesChecksum, want)
			}
		})
	}
}

func TestServiceNode_noRouteTable(t *testing.T) {
	tests := []struct {
		name   string
		config ServiceNodeConfig
	}{
		{name: "no routes"},
		{name: "Routes is an OpenAPI paths map", config: ServiceNodeConfig{Routes: map[string]any{"/users": map[string]any{}}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fetchServedManifest(t, tt.config).RouteTable; got != nil {
				t.Errorf("route_table = %+v, want none", got)
			}
		})
	}
}
