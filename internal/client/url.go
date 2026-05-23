package client

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

const (
	nacosContextPath = "/nacos"
	// DefaultPort is the default Nacos server port when only host is provided.
	// 443 is chosen because the default deployment exposes HTTPS.
	DefaultPort = 443
)

// InferSchemeForPort returns "https" for well-known TLS ports (443, 8443)
// and "http" for everything else. Used when caller does not provide a scheme.
func InferSchemeForPort(port int) string {
	switch port {
	case 443, 8443:
		return "https"
	default:
		return "http"
	}
}

func NormalizeServerBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("server address is required")
	}
	if !strings.Contains(raw, "://") {
		if !strings.Contains(raw, ":") {
			raw = fmt.Sprintf("%s:%d", raw, DefaultPort)
		}
		// Infer scheme from port: 443/8443 -> https, else http.
		// SplitHostPort handles IPv6 brackets correctly.
		port := 0
		if _, portStr, err := net.SplitHostPort(raw); err == nil {
			port, _ = strconv.Atoi(portStr)
		}
		raw = InferSchemeForPort(port) + "://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid server address %q: %w", raw, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("unsupported server scheme %q: use http or https", u.Scheme)
	}
	if u.Host == "" {
		return "", fmt.Errorf("invalid server address %q: missing host", raw)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("server address must not include query or fragment")
	}

	path := strings.TrimRight(u.EscapedPath(), "/")
	switch path {
	case "", nacosContextPath:
		u.Path = nacosContextPath
	case "/":
		u.Path = nacosContextPath
	default:
		return "", fmt.Errorf("unsupported server path %q: use root or /nacos", u.Path)
	}
	u.RawPath = ""
	return strings.TrimRight(u.String(), "/"), nil
}

func (c *NacosClient) BuildURL(path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return strings.TrimRight(c.BaseURL, "/") + path
}
