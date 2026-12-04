package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSaveDockerProviderSendsNullsForPublicImages(t *testing.T) {
	var body map[string]interface{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decoding body: %v", err)
		}
		_, _ = w.Write([]byte("true"))
	}))
	defer srv.Close()

	err := NewDokployClient(srv.URL, "key").SaveDockerProvider(SaveDockerProviderInput{
		ApplicationID: "app-1",
		DockerImage:   "nginx:alpine",
	})
	if err != nil {
		t.Fatalf("SaveDockerProvider: %v", err)
	}
	if body["dockerImage"] != "nginx:alpine" {
		t.Errorf("dockerImage = %v, want nginx:alpine", body["dockerImage"])
	}
	for _, key := range []string{"username", "password", "registryUrl"} {
		v, ok := body[key]
		if !ok {
			t.Errorf("%s missing from the request, want null", key)
		} else if v != nil {
			t.Errorf("%s = %v, want null", key, v)
		}
	}
}
