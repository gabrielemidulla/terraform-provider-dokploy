package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestServerValidationMissing(t *testing.T) {
	var ready ServerValidation
	ready.Docker.Enabled = true
	ready.Traefik.Enabled = true
	ready.IsSwarmInstalled = true
	ready.IsDokployNetworkInstalled = true

	dockerOnly := ServerValidation{}
	dockerOnly.Docker.Enabled = true

	tests := []struct {
		name       string
		v          ServerValidation
		serverType string
		want       []string
	}{
		{"ready deploy server", ready, "deploy", nil},
		{"fresh deploy server", ServerValidation{}, "deploy",
			[]string{"Docker", "Docker Swarm", "dokploy-network", "Traefik"}},
		{"build server only needs Docker", dockerOnly, "build", nil},
		{"build server without Docker", ServerValidation{}, "build", []string{"Docker"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.v.Missing(tt.serverType); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Missing(%q) = %v, want %v", tt.serverType, got, tt.want)
			}
		})
	}
}

func TestSetupAndValidateServer(t *testing.T) {
	var setupBody map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/server.setup":
			if err := json.NewDecoder(r.Body).Decode(&setupBody); err != nil {
				t.Errorf("decoding setup body: %v", err)
			}
			_, _ = w.Write([]byte("true"))
		case r.Method == http.MethodGet && r.URL.Path == "/server.validate":
			if got := r.URL.Query().Get("serverId"); got != "srv-1" {
				t.Errorf("validate serverId = %q, want srv-1", got)
			}
			_, _ = w.Write([]byte(`{"docker":{"version":"28.5.2","enabled":true},` +
				`"traefik":{"version":"0.0.0","enabled":false},` +
				`"isDokployNetworkInstalled":true,"isSwarmInstalled":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewDokployClient(srv.URL, "key")

	if err := c.SetupServer("srv-1"); err != nil {
		t.Fatalf("SetupServer: %v", err)
	}
	if setupBody["serverId"] != "srv-1" {
		t.Errorf("setup body = %v, want serverId srv-1", setupBody)
	}

	v, err := c.ValidateServer("srv-1")
	if err != nil {
		t.Fatalf("ValidateServer: %v", err)
	}
	if got := v.Missing("deploy"); !reflect.DeepEqual(got, []string{"Traefik"}) {
		t.Errorf("Missing = %v, want [Traefik]", got)
	}
}
