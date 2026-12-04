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

func TestStringOrNull(t *testing.T) {
	if got := stringOrNull(""); !got.IsNull() {
		t.Errorf(`stringOrNull("") = %v, want null`, got)
	}
	if got := stringOrNull("x"); got.ValueString() != "x" {
		t.Errorf(`stringOrNull("x") = %v, want "x"`, got)
	}
}
