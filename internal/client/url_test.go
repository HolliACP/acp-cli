package client

import "testing"

func TestNormalizeServerBaseURL(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"host port 8848 -> http (Nacos default)", "host:8848", "http://host:8848/nacos"},
		{"host port 80 -> http", "host:80", "http://host:80/nacos"},
		{"host port 443 -> https (auto-inferred)", "host:443", "https://host:443/nacos"},
		{"host port 8443 -> https (auto-inferred)", "host:8443", "https://host:8443/nacos"},
		{"host only -> default 443 + https", "host", "https://host:443/nacos"},
		{"http URL keeps scheme even on 443", "http://host:443", "http://host:443/nacos"},
		{"https host", "https://acp-store.hollicube.com", "https://acp-store.hollicube.com/nacos"},
		{"https trailing slash", "https://acp-store.hollicube.com/", "https://acp-store.hollicube.com/nacos"},
		{"https nacos path", "https://acp-store.hollicube.com/nacos/", "https://acp-store.hollicube.com/nacos"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeServerBaseURL(tc.raw)
			if err != nil {
				t.Fatalf("NormalizeServerBaseURL() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("NormalizeServerBaseURL() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestNormalizeServerBaseURLRejectsUnsupportedInput(t *testing.T) {
	cases := []string{"", "ftp://host", "https://host/foo", "https://host/nacos?x=1", "https://host/nacos#frag"}
	for _, raw := range cases {
		t.Run(raw, func(t *testing.T) {
			if got, err := NormalizeServerBaseURL(raw); err == nil {
				t.Fatalf("NormalizeServerBaseURL(%q) = %q, want error", raw, got)
			}
		})
	}
}

func TestInferSchemeForPort(t *testing.T) {
	cases := []struct {
		port int
		want string
	}{
		{443, "https"},
		{8443, "https"},
		{80, "http"},
		{8080, "http"},
		{8848, "http"},
		{0, "http"},
	}
	for _, tc := range cases {
		if got := InferSchemeForPort(tc.port); got != tc.want {
			t.Errorf("InferSchemeForPort(%d) = %q, want %q", tc.port, got, tc.want)
		}
	}
}

func TestBuildURL(t *testing.T) {
	c := &NacosClient{BaseURL: "https://acp-store.hollicube.com/nacos"}
	if got, want := c.BuildURL("/v3/client/ai/skills"), "https://acp-store.hollicube.com/nacos/v3/client/ai/skills"; got != want {
		t.Fatalf("BuildURL() = %q, want %q", got, want)
	}
	if got, want := c.BuildURL("v1/auth/login"), "https://acp-store.hollicube.com/nacos/v1/auth/login"; got != want {
		t.Fatalf("BuildURL() = %q, want %q", got, want)
	}
}
