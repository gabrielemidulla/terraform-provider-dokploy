package provider

import "testing"

func TestAPIBaseURL(t *testing.T) {
	tests := map[string]string{
		"https://dokploy.example.com":      "https://dokploy.example.com/api",
		"https://dokploy.example.com/":     "https://dokploy.example.com/api",
		"https://dokploy.example.com/api":  "https://dokploy.example.com/api",
		"https://dokploy.example.com/api/": "https://dokploy.example.com/api",
		"http://localhost:3100":            "http://localhost:3100/api",
	}
	for in, want := range tests {
		if got := apiBaseURL(in); got != want {
			t.Errorf("apiBaseURL(%q) = %q, want %q", in, got, want)
		}
	}
}
