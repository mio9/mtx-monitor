package main

import (
	"fmt"
	"os"

	"mio9/mtx-monitor/internal/cli"
	"mio9/mtx-monitor/internal/config"
	"mio9/mtx-monitor/internal/constants"
	"mio9/mtx-monitor/internal/tui"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   constants.CommandName,
	Short: "MediaMTX publisher bitrate monitor and dashboard",
	Long: constants.CommandName + ` polls MediaMTX for publishing sessions, tracks their bitrates,
and can kick over-limit publishers. Runs an interactive TUI by default,
or headless CLI mode with --noui.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}

		noUi, _ := cmd.Flags().GetBool("noui")
		if noUi {
			return cli.RunCLI(cfg)
		}
		return tui.RunTUI(*cfg)
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(constants.CommandName + " v0.1.0 (Go)")
	},
}

func init() {
	rootCmd.Flags().BoolP("noui", "", false, "Run in headless CLI mode (no TUI)")
	rootCmd.Flags().BoolP("help", "h", false, "Help for "+constants.CommandName)
	rootCmd.AddCommand(versionCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
