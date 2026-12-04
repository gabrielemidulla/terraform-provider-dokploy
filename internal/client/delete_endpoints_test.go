package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Dokploy answers a misspelled procedure with 404, which Delete methods treat
// as "already gone", so a wrong endpoint name silently leaves resources
// behind. Pin the names the API actually has.
func TestDeleteEndpoints(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte("{}"))
	}))
	defer srv.Close()
	c := NewDokployClient(srv.URL, "key")

	tests := []struct {
		name   string
		delete func() error
		want   string
	}{
		{"application", func() error { return c.DeleteApplication("id") }, "/application.delete"},
		{"domain", func() error { return c.DeleteDomain("id") }, "/domain.delete"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.delete(); err != nil {
				t.Fatalf("delete: %v", err)
			}
			if gotPath != tt.want {
				t.Errorf("called %s, want %s", gotPath, tt.want)
			}
		})
	}
}
