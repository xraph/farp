package farp

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

const fiveGiB = int64(5) << 30

func TestRouteDescriptor_MaxBodySizeJSON(t *testing.T) {
	tests := []struct {
		name      string
		route     RouteDescriptor
		wantField bool
	}{
		{
			name:      "set limit is serialized",
			route:     RouteDescriptor{Path: "/upload", Methods: []string{"POST"}, Protocol: "rest", MaxBodySize: fiveGiB},
			wantField: true,
		},
		{
			name:      "zero limit is omitted",
			route:     RouteDescriptor{Path: "/users", Methods: []string{"GET"}, Protocol: "rest"},
			wantField: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.route)
			if err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}

			if got := strings.Contains(string(data), `"max_body_size"`); got != tt.wantField {
				t.Fatalf("max_body_size present = %v, want %v in %s", got, tt.wantField, data)
			}

			var decoded RouteDescriptor
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}

			if decoded.MaxBodySize != tt.route.MaxBodySize {
				t.Errorf("MaxBodySize = %d, want %d", decoded.MaxBodySize, tt.route.MaxBodySize)
			}
		})
	}
}

// v131RouteDescriptor is RouteDescriptor as released in farp 1.3.1, before
// max_body_size existed.
type v131RouteDescriptor struct {
	Path     string   `json:"path"`
	Methods  []string `json:"methods,omitempty"`
	Protocol string   `json:"protocol"`
	Timeout  string   `json:"timeout,omitempty"`
}

func TestRouteDescriptor_MaxBodySizeCompatibility(t *testing.T) {
	t.Run("older decoder accepts a route carrying the field", func(t *testing.T) {
		data := []byte(`{"path":"/upload","methods":["POST"],"protocol":"rest","timeout":"2h","max_body_size":5368709120}`)

		var old v131RouteDescriptor
		if err := json.Unmarshal(data, &old); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}

		if old.Path != "/upload" || old.Timeout != "2h" {
			t.Errorf("decoded %+v", old)
		}
	})

	t.Run("new decoder accepts a manifest without the field", func(t *testing.T) {
		data := []byte(`{"version":"1.3.1","service_name":"svc","service_version":"1","instance_id":"i",` +
			`"schemas":[],"capabilities":[],"endpoints":{"health":"/health"},"routing":{"strategy":"service"},` +
			`"route_table":[{"path":"/users","methods":["GET"],"protocol":"rest"}],"updated_at":0,"checksum":""}`)

		manifest, err := FromJSON(data)
		if err != nil {
			t.Fatalf("FromJSON() error = %v", err)
		}

		if got := manifest.RouteTable[0].MaxBodySize; got != 0 {
			t.Errorf("MaxBodySize = %d, want 0", got)
		}
	})
}

func TestManifestValidate_maxBodySize(t *testing.T) {
	tests := []struct {
		name        string
		maxBodySize int64
		wantErr     bool
	}{
		{name: "unset", maxBodySize: 0},
		{name: "positive", maxBodySize: fiveGiB},
		{name: "negative", maxBodySize: -1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manifest := NewManifest("svc", "v1.0.0", "instance-1")
			manifest.Endpoints.Health = "/health"
			manifest.RouteTable = []RouteDescriptor{
				{Path: "/upload", Methods: []string{"POST"}, Protocol: "rest", MaxBodySize: tt.maxBodySize},
			}

			err := manifest.Validate()
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("Validate() error = %v", err)
				}

				return
			}

			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("Validate() error = %v, want *ValidationError", err)
			}

			if validationErr.Field != "route_table[0].max_body_size" {
				t.Errorf("Field = %q", validationErr.Field)
			}
		})
	}
}

// The vectors are shared with the Rust and TypeScript tests, so passing here
// and there means all three hash the same manifest to the same bytes.
func TestCalculateRoutesChecksum_goldenVectors(t *testing.T) {
	raw, err := os.ReadFile("testdata/routes_checksum_vectors.json")
	if err != nil {
		t.Fatalf("read vectors: %v", err)
	}

	var file struct {
		Vectors []struct {
			Name           string          `json:"name"`
			Manifest       json.RawMessage `json:"manifest"`
			RoutesChecksum string          `json:"routes_checksum"`
		} `json:"vectors"`
	}

	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatalf("decode vectors: %v", err)
	}

	if len(file.Vectors) == 0 {
		t.Fatal("no vectors")
	}

	for _, v := range file.Vectors {
		t.Run(v.Name, func(t *testing.T) {
			manifest, err := FromJSON(v.Manifest)
			if err != nil {
				t.Fatalf("FromJSON() error = %v", err)
			}

			got, err := CalculateRoutesChecksum(manifest)
			if err != nil {
				t.Fatalf("CalculateRoutesChecksum() error = %v", err)
			}

			if got != v.RoutesChecksum {
				t.Errorf("routes checksum = %s, want %s", got, v.RoutesChecksum)
			}
		})
	}
}

func TestCalculateRoutesChecksum_limitChanges(t *testing.T) {
	base := func() *SchemaManifest {
		m := NewManifest("svc", "v1.0.0", "instance-1")
		m.Endpoints.Health = "/health"
		m.RouteTable = []RouteDescriptor{
			{Path: "/upload", Methods: []string{"POST"}, Protocol: "rest"},
			{Path: "/upload", Methods: []string{"GET"}, Protocol: "rest"},
		}

		return m
	}

	checksum := func(t *testing.T, m *SchemaManifest) string {
		t.Helper()

		c, err := CalculateRoutesChecksum(m)
		if err != nil {
			t.Fatalf("CalculateRoutesChecksum() error = %v", err)
		}

		return c
	}

	unchanged := checksum(t, base())

	tests := []struct {
		name   string
		mutate func(m *SchemaManifest)
		same   bool
	}{
		{
			name:   "max_body_size changes the checksum",
			mutate: func(m *SchemaManifest) { m.RouteTable[0].MaxBodySize = fiveGiB },
		},
		{
			name:   "timeout changes the checksum",
			mutate: func(m *SchemaManifest) { m.RouteTable[0].Timeout = "2h" },
		},
		{
			name: "input order of routes sharing a path does not matter",
			mutate: func(m *SchemaManifest) {
				m.RouteTable[0], m.RouteTable[1] = m.RouteTable[1], m.RouteTable[0]
			},
			same: true,
		},
		{
			name:   "empty rewrite list hashes like an absent one",
			mutate: func(m *SchemaManifest) { m.Routing.Rewrite = []PathRewrite{} },
			same:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := base()
			tt.mutate(m)

			if got := checksum(t, m) == unchanged; got != tt.same {
				t.Errorf("checksum unchanged = %v, want %v", got, tt.same)
			}
		})
	}
}
