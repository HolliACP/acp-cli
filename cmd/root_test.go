package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
)

func TestPersistentPreRunUsesNacosEnvConfig(t *testing.T) {
	resetRootConfigForTest(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("HOLLIACP_HOST", "127.0.0.1")
	t.Setenv("HOLLIACP_PORT", "8848")
	t.Setenv("HOLLIACP_NAMESPACE", "env-ns")

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	// Port 8848 -> http scheme inferred.
	if serverAddr != "http://127.0.0.1:8848" {
		t.Fatalf("serverAddr = %q, want %q", serverAddr, "http://127.0.0.1:8848")
	}
	if namespace != "env-ns" {
		t.Fatalf("namespace = %q, want %q", namespace, "env-ns")
	}
}

func TestPersistentPreRunConfigOverridesNacosEnvConfig(t *testing.T) {
	resetRootConfigForTest(t)
	t.Setenv("HOLLIACP_HOST", "127.0.0.1")
	t.Setenv("HOLLIACP_PORT", "8848")
	t.Setenv("HOLLIACP_NAMESPACE", "env-ns")

	dir := t.TempDir()
	configFile = filepath.Join(dir, "local.conf")
	if err := os.WriteFile(configFile, []byte("host: 10.0.0.1\nport: 8849\nnamespace: file-ns\n"), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if serverAddr != "10.0.0.1:8849" {
		t.Fatalf("serverAddr = %q, want %q", serverAddr, "10.0.0.1:8849")
	}
	if namespace != "file-ns" {
		t.Fatalf("namespace = %q, want %q", namespace, "file-ns")
	}
}

func TestPersistentPreRunCommandLineIgnoresInvalidEnvPort(t *testing.T) {
	resetRootConfigForTest(t)
	t.Setenv("HOLLIACP_PORT", "bad-port")
	host = "10.0.0.1"
	port = 8849

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	// Port 8849 -> http scheme inferred (not 443/8443).
	if serverAddr != "http://10.0.0.1:8849" {
		t.Fatalf("serverAddr = %q, want %q", serverAddr, "http://10.0.0.1:8849")
	}
}

func TestPersistentPreRunConfigIgnoresInvalidEnvPort(t *testing.T) {
	resetRootConfigForTest(t)
	t.Setenv("HOLLIACP_PORT", "bad-port")

	dir := t.TempDir()
	configFile = filepath.Join(dir, "local.conf")
	if err := os.WriteFile(configFile, []byte("host: 10.0.0.1\nport: 8849\n"), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if serverAddr != "10.0.0.1:8849" {
		t.Fatalf("serverAddr = %q, want %q", serverAddr, "10.0.0.1:8849")
	}
}

func TestPersistentPreRunDoesNotAutoDetectStsHiclaw(t *testing.T) {
	resetRootConfigForTest(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("HOLLIACP_HOST", "127.0.0.1")
	t.Setenv("HICLAW_CONTROLLER_URL", "http://controller")
	t.Setenv("HICLAW_AUTH_TOKEN_FILE", filepath.Join(t.TempDir(), "token"))

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if authType != "" {
		t.Fatalf("authType = %q, want empty", authType)
	}
	if stsURL != "" {
		t.Fatalf("stsURL = %q, want empty", stsURL)
	}
	if stsAuthToken != "" {
		t.Fatalf("stsAuthToken = %q, want empty", stsAuthToken)
	}
}

func TestPersistentPreRunKeepsHTTPSServerURL(t *testing.T) {
	resetRootConfigForTest(t)
	serverAddr = "https://acp-store.hollicube.com"

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if serverAddr != "https://acp-store.hollicube.com" {
		t.Fatalf("serverAddr = %q, want %q", serverAddr, "https://acp-store.hollicube.com")
	}
}

func TestPersistentPreRunBuildsHTTPSFromHostSchemePort(t *testing.T) {
	resetRootConfigForTest(t)
	host = "acp-store.hollicube.com"
	port = 443
	scheme = "https"

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if serverAddr != "https://acp-store.hollicube.com:443" {
		t.Fatalf("serverAddr = %q, want %q", serverAddr, "https://acp-store.hollicube.com:443")
	}
}

func TestPersistentPreRunInferHTTPSFromPort443(t *testing.T) {
	resetRootConfigForTest(t)
	host = "acp-store.hollicube.com"
	port = 443
	// No scheme/protocol provided; expect inference.

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if serverAddr != "https://acp-store.hollicube.com:443" {
		t.Fatalf("serverAddr = %q, want %q", serverAddr, "https://acp-store.hollicube.com:443")
	}
}

func TestPersistentPreRunProtocolAliasMergesIntoScheme(t *testing.T) {
	resetRootConfigForTest(t)
	host = "acp-store.hollicube.com"
	port = 8848
	protocol = "https"

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	// --protocol should override port-based inference (8848 would default to http).
	if serverAddr != "https://acp-store.hollicube.com:8848" {
		t.Fatalf("serverAddr = %q, want %q", serverAddr, "https://acp-store.hollicube.com:8848")
	}
}

func TestPersistentPreRunDefaultServerIsHTTPS443(t *testing.T) {
	resetRootConfigForTest(t)
	// Use an empty config file to skip the interactive prompt path
	// and isolate the test on the default serverAddr fallback.
	dir := t.TempDir()
	configFile = filepath.Join(dir, "empty.conf")
	if err := os.WriteFile(configFile, []byte(""), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if serverAddr != "https://acp-store.hollicube.com:443" {
		t.Fatalf("serverAddr = %q, want %q", serverAddr, "https://acp-store.hollicube.com:443")
	}
}

func TestPersistentPreRunApiKeyFromFlag(t *testing.T) {
	resetRootConfigForTest(t)
	apiKey = "secret-token-from-cli"
	host = "acp-store.hollicube.com"
	port = 443

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if authType != "apikey" {
		t.Fatalf("authType = %q, want %q (apikey should auto-infer from --apikey flag)", authType, "apikey")
	}
	if apiKey != "secret-token-from-cli" {
		t.Fatalf("apiKey = %q, want %q", apiKey, "secret-token-from-cli")
	}
}

func TestPersistentPreRunApiKeyFromConfigFile(t *testing.T) {
	resetRootConfigForTest(t)
	dir := t.TempDir()
	configFile = filepath.Join(dir, "local.conf")
	body := "host: acp-store.hollicube.com\nport: 443\nauthType: apikey\napiKey: pk_live_xxx\n"
	if err := os.WriteFile(configFile, []byte(body), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if authType != "apikey" {
		t.Fatalf("authType = %q, want %q", authType, "apikey")
	}
	if apiKey != "pk_live_xxx" {
		t.Fatalf("apiKey = %q, want %q", apiKey, "pk_live_xxx")
	}
}

func TestPersistentPreRunApiKeyFlagOverridesConfig(t *testing.T) {
	resetRootConfigForTest(t)
	apiKey = "cli-wins"
	dir := t.TempDir()
	configFile = filepath.Join(dir, "local.conf")
	body := "host: acp-store.hollicube.com\nauthType: apikey\napiKey: pk_from_config\n"
	if err := os.WriteFile(configFile, []byte(body), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if apiKey != "cli-wins" {
		t.Fatalf("apiKey = %q, want %q (cli flag must beat config)", apiKey, "cli-wins")
	}
}

func TestPersistentPreRunConfigServerOverridesEnv(t *testing.T) {
	resetRootConfigForTest(t)
	t.Setenv("HOLLIACP_HOST", "127.0.0.1")
	t.Setenv("HOLLIACP_PORT", "8848")

	dir := t.TempDir()
	configFile = filepath.Join(dir, "local.conf")
	if err := os.WriteFile(configFile, []byte("server: https://acp-store.hollicube.com\nnamespace: file-ns\n"), 0600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	rootCmd.PersistentPreRun(&cobra.Command{Use: "skill-list"}, nil)

	if serverAddr != "https://acp-store.hollicube.com" {
		t.Fatalf("serverAddr = %q, want %q", serverAddr, "https://acp-store.hollicube.com")
	}
}

func resetRootConfigForTest(t *testing.T) {
	t.Helper()

	originalServerAddr := serverAddr
	originalScheme := scheme
	originalProtocol := protocol
	originalHost := host
	originalPort := port
	originalNamespace := namespace
	originalAuthType := authType
	originalUsername := username
	originalPassword := password
	originalAccessKey := accessKey
	originalSecretKey := secretKey
	originalSecurityToken := securityToken
	originalStsURL := stsURL
	originalStsAuthToken := stsAuthToken
	originalApiKey := apiKey
	originalConfigFile := configFile
	originalProfileName := profileName
	originalVerbose := verbose

	serverAddr = ""
	scheme = ""
	protocol = ""
	host = ""
	port = 0
	namespace = ""
	authType = ""
	username = ""
	password = ""
	accessKey = ""
	secretKey = ""
	securityToken = ""
	stsURL = ""
	stsAuthToken = ""
	apiKey = ""
	configFile = ""
	profileName = ""
	verbose = false

	t.Cleanup(func() {
		serverAddr = originalServerAddr
		scheme = originalScheme
		protocol = originalProtocol
		host = originalHost
		port = originalPort
		namespace = originalNamespace
		authType = originalAuthType
		username = originalUsername
		password = originalPassword
		accessKey = originalAccessKey
		secretKey = originalSecretKey
		securityToken = originalSecurityToken
		stsURL = originalStsURL
		stsAuthToken = originalStsAuthToken
		apiKey = originalApiKey
		configFile = originalConfigFile
		profileName = originalProfileName
		verbose = originalVerbose
	})
}
