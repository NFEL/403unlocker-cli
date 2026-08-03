package cli

import (
	"fmt"
	"os"

	"github.com/403unlocker/403unlocker-cli/internal/common"
	"github.com/spf13/cobra"
)

var Version = "dev" // <- Injected by ldflags

var rootCmd = &cobra.Command{
	Use:     "403unlocker",
	Short:   "403Unlocker-CLI is a versatile command-line tool designed to bypass 403 restrictions effectively",
	Long:    `403Unlocker-CLI is a versatile command-line tool designed to bypass 403 restrictions effectively`,
	Version: Version, // Enables --version flag
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(
		&common.DNS_CONFIG_URL,
		"dns-config-url",
		common.DNS_CONFIG_URL,
		"URL used to download the DNS server list (env: UNLOCKER_DNS_CONFIG_URL)",
	)
	rootCmd.PersistentFlags().StringVar(
		&common.DOCKER_CONFIG_URL,
		"docker-config-url",
		common.DOCKER_CONFIG_URL,
		"URL used to download the Docker registry list (env: UNLOCKER_DOCKER_CONFIG_URL)",
	)
}
