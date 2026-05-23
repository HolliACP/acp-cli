package cmd

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/holliacp/acp-cli/internal/client"
	"github.com/holliacp/acp-cli/internal/config"
	"github.com/holliacp/acp-cli/internal/terminal"
	"github.com/spf13/cobra"
)

var (
	serverAddr    string
	scheme        string
	protocol      string // alias of --scheme; merged into scheme in PreRun
	host          string
	port          int
	namespace     string
	authType      string
	username      string
	password      string
	accessKey     string
	secretKey     string
	securityToken string
	stsURL        string
	stsAuthToken  string
	apiKey        string // --apikey: long-lived Bearer token (overrides profile)
	configFile    string
	profileName   string // Profile name for config file (default, dev, prod, etc.)
	verbose       bool   // Enable verbose/debug output
)

// defaultServerHost is the fallback Nacos host when no configuration is provided.
const defaultServerHost = "acp-store.hollicube.com"

var rootCmd = &cobra.Command{
	Use:   "acp-cli",
	Short: "ACP CLI - A command-line tool for managing Nacos configurations and skills",
	Long: `ACP CLI is a powerful command-line tool for interacting with Nacos.
It supports configuration management, skill management, and provides an interactive terminal.

Examples:
  acp-cli                 # Use default config (~/.acp-cli/default.conf)
  acp-cli --profile dev   # Use dev config (~/.acp-cli/dev.conf)
  acp-cli --profile prod  # Use prod config (~/.acp-cli/prod.conf)
  acp-cli profile edit    # Edit default config
  acp-cli profile edit dev   # Edit dev config
  acp-cli profile show    # Show default config
  acp-cli profile show dev   # Show dev config`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Skip config loading for help, completion, and profile subcommands
		skipCommands := map[string]bool{
			"help": true, "completion": true,
			"profile": true, "edit": true, "show": true,
		}
		if skipCommands[cmd.Name()] {
			return
		}

		// Determine config loading strategy
		// Priority: --config > profile config > env vars > default
		var fileConfig *config.Config
		var err error

		// Check if any connection parameters are provided via command line
		hasCommandLineConfig := host != "" || port > 0 || serverAddr != "" || scheme != "" || protocol != "" || username != "" || password != "" || accessKey != "" || secretKey != "" || securityToken != "" || apiKey != "" || authType == "sts-hiclaw"
		envHost := strings.TrimSpace(os.Getenv("HOLLIACP_HOST"))
		envNamespace := strings.TrimSpace(os.Getenv("HOLLIACP_NAMESPACE"))
		envPortRaw := strings.TrimSpace(os.Getenv("HOLLIACP_PORT"))
		hasEnvConfig := envHost != "" || envPortRaw != "" || envNamespace != ""

		// Merge --protocol into --scheme (--scheme wins when both are set).
		if scheme == "" && protocol != "" {
			scheme = protocol
		}

		if configFile != "" {
			// Explicit config file specified
			fileConfig, err = config.LoadConfig(configFile)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: Failed to load config file: %v\n", err)
			}
		} else if !hasCommandLineConfig {
			// No command line config provided, use profile-based config
			envName := config.DefaultProfile
			if profileName != "" {
				envName = profileName
			}
			if hasEnvConfig {
				configPath, pathErr := config.GetProfileConfigPath(envName)
				if pathErr != nil {
					fmt.Fprintf(os.Stderr, "Warning: Failed to resolve profile config path: %v\n", pathErr)
				} else if _, statErr := os.Stat(configPath); statErr == nil {
					fileConfig, err = config.LoadConfig(configPath)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Warning: Failed to load config file: %v\n", err)
					}
				}
			} else {
				// This will load, prompt for missing fields, and save
				fileConfig, _, err = config.LoadOrCreateConfig(envName)
				if err != nil {
					fmt.Fprintf(os.Stderr, "Error: Failed to load or create config: %v\n", err)
					os.Exit(1)
				}
			}
		}

		// Apply configuration with priority: command line > config file > env vars > default
		envPort := 0
		// Server address: --server has highest priority
		if serverAddr == "" {
			// Try to build from --host and --port
			if host != "" {
				if strings.Contains(host, "://") {
					fmt.Fprintf(os.Stderr, "Error: --host expects a hostname, use --server for full URLs\n")
					os.Exit(1)
				}
				serverAddr = buildServerFromHostPort(host, port, scheme)
			} else if port > 0 {
				// Only port specified, use the local default host.
				serverAddr = buildServerFromHostPort("127.0.0.1", port, scheme)
			} else if fileConfig != nil && fileConfig.GetServer() != "" {
				// Use from config file
				serverAddr = fileConfig.GetServer()
			} else if envHost != "" {
				envPort = parseNacosEnvPort(envPortRaw)
				serverAddr = buildServerFromHostPort(envHost, envPort, "")
			} else if envPortRaw != "" {
				serverAddr = buildServerFromHostPort("127.0.0.1", parseNacosEnvPort(envPortRaw), "")
			}
		}

		// Namespace: command line > config file > env var > default (empty)
		if namespace == "" && fileConfig != nil && fileConfig.Namespace != "" {
			namespace = fileConfig.Namespace
		}
		if namespace == "" && envNamespace != "" {
			namespace = envNamespace
		}

		// AuthType: command line > config file > env var > client credential inference
		if authType == "" && fileConfig != nil && fileConfig.AuthType != "" {
			authType = fileConfig.AuthType
		}
		if authType == "" {
			if envAuthType := os.Getenv("HOLLIACP_AUTH_TYPE"); envAuthType != "" {
				authType = envAuthType
			}
		}

		// Username: command line > config file
		if username == "" && fileConfig != nil && fileConfig.Username != "" {
			username = fileConfig.Username
		}

		// Password: command line > config file
		if password == "" && fileConfig != nil && fileConfig.Password != "" {
			password = fileConfig.Password
		}

		// AccessKey / SecretKey / SecurityToken: command line > config file
		if accessKey == "" && fileConfig != nil {
			accessKey = fileConfig.AccessKey
		}
		if secretKey == "" && fileConfig != nil {
			secretKey = fileConfig.SecretKey
		}
		if securityToken == "" && fileConfig != nil {
			securityToken = fileConfig.SecurityToken
		}

		// ApiKey: command line > config file
		if apiKey == "" && fileConfig != nil {
			apiKey = fileConfig.ApiKey
		}

		// AuthType inference when not explicitly set: apikey takes priority over
		// username/password so that `--apikey xxx --username yyy` still uses apikey.
		if authType == "" && apiKey != "" {
			authType = client.AuthTypeApiKey
		}

		// Set default server address only when neither --host nor --port is provided.
		if serverAddr == "" {
			serverAddr = fmt.Sprintf("https://%s:%d", defaultServerHost, client.DefaultPort)
		}

		// For sts-hiclaw auth, read HICLAW_CONTROLLER_URL and HICLAW_AUTH_TOKEN_FILE from environment variables
		if authType == "sts-hiclaw" {
			if stsURL == "" {
				controllerURL := os.Getenv("HICLAW_CONTROLLER_URL")
				if controllerURL != "" {
					stsURL = strings.TrimRight(controllerURL, "/") + "/api/v1/credentials/sts"
				}
			}
			if stsAuthToken == "" {
				tokenFile := os.Getenv("HICLAW_AUTH_TOKEN_FILE")
				if tokenFile != "" {
					data, err := os.ReadFile(tokenFile)
					if err != nil {
						fmt.Fprintf(os.Stderr, "Error: failed to read HICLAW_AUTH_TOKEN_FILE (%s): %v\n", tokenFile, err)
						os.Exit(1)
					}
					stsAuthToken = strings.TrimSpace(string(data))
				}
			}
			if stsURL == "" || stsAuthToken == "" {
				fmt.Fprintf(os.Stderr, "Error: sts-hiclaw auth requires HICLAW_CONTROLLER_URL and HICLAW_AUTH_TOKEN_FILE environment variables\n")
				os.Exit(1)
			}
		}

		if verbose {
			fmt.Fprintf(os.Stderr, "[debug] authType=%s\n", authType)
			fmt.Fprintf(os.Stderr, "[debug] serverAddr=%s\n", serverAddr)
			fmt.Fprintf(os.Stderr, "[debug] namespace=%s\n", namespace)
			if apiKey != "" {
				masked := apiKey
				if len(masked) > 8 {
					masked = masked[:4] + "..." + masked[len(masked)-4:]
				}
				fmt.Fprintf(os.Stderr, "[debug] apiKey=%s\n", masked)
			}
			if stsURL != "" {
				fmt.Fprintf(os.Stderr, "[debug] stsURL=%s\n", stsURL)
			}
			if stsAuthToken != "" {
				masked := stsAuthToken
				if len(masked) > 10 {
					masked = masked[:10] + "..."
				}
				fmt.Fprintf(os.Stderr, "[debug] stsAuthToken=%s\n", masked)
			}
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		// Default behavior: start interactive terminal
		nacosClient := mustNewNacosClient()
		term := terminal.NewTerminal(nacosClient)
		if err := term.Start(); err != nil {
			checkError(err)
		}
	},
}

// SetVersionInfo sets the version information for the root command.
// Called from main.go with values injected via ldflags.
func SetVersionInfo(version, commit, date string) {
	rootCmd.Version = fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, date)
	rootCmd.InitDefaultVersionFlag()
	if flag := rootCmd.Flags().Lookup("version"); flag != nil {
		flag.Shorthand = "v"
	}
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

func parseNacosEnvPort(rawPort string) int {
	if rawPort == "" {
		return 0
	}
	envPort, err := strconv.Atoi(rawPort)
	if err != nil || envPort <= 0 {
		fmt.Fprintf(os.Stderr, "Error: invalid HOLLIACP_PORT value %q\n", rawPort)
		os.Exit(1)
	}
	return envPort
}

func buildServerFromHostPort(host string, port int, scheme string) string {
	server := host
	if port > 0 {
		server = fmt.Sprintf("%s:%d", host, port)
	} else if !strings.Contains(host, ":") {
		server = fmt.Sprintf("%s:%d", host, client.DefaultPort)
		port = client.DefaultPort
	}
	if scheme == "" {
		// If host already contains an explicit port, infer from that port.
		// Otherwise port variable above already captures the default we just set.
		effectivePort := port
		if effectivePort == 0 {
			if _, portStr, err := net.SplitHostPort(server); err == nil {
				if p, perr := strconv.Atoi(portStr); perr == nil {
					effectivePort = p
				}
			}
		}
		scheme = client.InferSchemeForPort(effectivePort)
	}
	scheme = strings.ToLower(strings.TrimSpace(scheme))
	if scheme != "http" && scheme != "https" {
		fmt.Fprintf(os.Stderr, "Error: invalid scheme/protocol value %q (expect http or https)\n", scheme)
		os.Exit(1)
	}
	return scheme + "://" + server
}

func init() {
	// Global flags - new style
	rootCmd.PersistentFlags().StringVar(&host, "host", "", "Nacos server host (default: acp-store.hollicube.com)")
	rootCmd.PersistentFlags().IntVar(&port, "port", 0, "Nacos server port (default: 443 when used with --host)")
	rootCmd.PersistentFlags().StringVar(&scheme, "scheme", "", "Nacos server scheme for --host/--port: http | https (auto-inferred from port: 443/8443 -> https)")
	rootCmd.PersistentFlags().StringVar(&protocol, "protocol", "", "Alias of --scheme: http | https")
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "", "Path to configuration file")
	rootCmd.PersistentFlags().StringVar(&profileName, "profile", "", "Profile name (e.g., dev, prod). Loads ~/.acp-cli/<profile>.conf")

	// Global flags - legacy style (for backward compatibility)
	rootCmd.PersistentFlags().StringVarP(&serverAddr, "server", "s", "", "Nacos server address or URL (e.g., https://acp-store.hollicube.com or acp-store.hollicube.com:443)")
	rootCmd.PersistentFlags().StringVarP(&namespace, "namespace", "n", "", "Namespace ID")
	rootCmd.PersistentFlags().StringVar(&authType, "auth-type", "", "Auth type: nacos | aliyun | sts-hiclaw | apikey")
	rootCmd.PersistentFlags().StringVarP(&username, "username", "u", "", "Username (nacos auth)")
	rootCmd.PersistentFlags().StringVarP(&password, "password", "p", "", "Password (nacos auth)")
	rootCmd.PersistentFlags().StringVar(&accessKey, "access-key", "", "AccessKey (aliyun/sts-hiclaw auth)")
	rootCmd.PersistentFlags().StringVar(&secretKey, "secret-key", "", "SecretKey (aliyun/sts-hiclaw auth)")
	rootCmd.PersistentFlags().StringVar(&securityToken, "security-token", "", "STS SecurityToken (sts-hiclaw auth)")
	rootCmd.PersistentFlags().StringVar(&apiKey, "apikey", "", "API key (apikey auth). Used as Authorization: Bearer <apikey>")
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "Enable verbose/debug output")
}

func checkError(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// mustNewNacosClient creates a NacosClient and exits with a clear error message on failure (e.g. login failed).
func mustNewNacosClient() *client.NacosClient {
	c, err := client.NewNacosClient(serverAddr, namespace, authType, username, password, accessKey, secretKey, securityToken, stsURL, stsAuthToken, apiKey, func(c *client.NacosClient) {
		c.Verbose = verbose
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	return c
}
