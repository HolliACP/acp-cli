package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion script",
	Long: `Generate shell completion script for acp-cli.

This command generates shell completion scripts that enable tab completion
for commands and flags in your shell.

Examples:
  # Generate bash completion
  acp-cli completion bash > /etc/bash_completion.d/acp-cli

  # Generate zsh completion
  acp-cli completion zsh > /usr/local/share/zsh/site-functions/_acp-cli

  # Generate fish completion
  acp-cli completion fish > ~/.config/fish/completions/acp-cli.fish

  # For macOS bash users
  acp-cli completion bash > /usr/local/etc/bash_completion.d/acp-cli

Setup instructions:
  Bash:
    $ source <(acp-cli completion bash)
    # To load completions for every session, add to ~/.bashrc:
    $ echo 'source <(acp-cli completion bash)' >> ~/.bashrc

  Zsh:
    # If shell completion is not already enabled, enable it:
    $ echo "autoload -U compinit; compinit" >> ~/.zshrc
    # Load completions for every session:
    $ acp-cli completion zsh > "${fpath[1]}/_acp-cli"
    $ source ~/.zshrc

  Fish:
    $ acp-cli completion fish | source
    # To load completions for every session:
    $ acp-cli completion fish > ~/.config/fish/completions/acp-cli.fish`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "bash":
			cmd.Root().GenBashCompletion(os.Stdout)
		case "zsh":
			cmd.Root().GenZshCompletion(os.Stdout)
		case "fish":
			cmd.Root().GenFishCompletion(os.Stdout, true)
		case "powershell":
			cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
		}
	},
}

func init() {
	rootCmd.AddCommand(completionCmd)
}
