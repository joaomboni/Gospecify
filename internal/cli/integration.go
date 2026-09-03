package cli

import (
	"fmt"

	"github.com/gospecify/gospecify/internal/domain"
	"github.com/gospecify/gospecify/internal/version"
	"github.com/spf13/cobra"
)

func newIntegrationCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "integration",
		Short: "Manage AI assistant integrations",
	}

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List available integrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, i := range domain.AllIntegrations() {
				fmt.Printf("%-14s %s\n", i.Key, i.DisplayName)
			}
			return nil
		},
	}

	cmd.AddCommand(listCmd)
	return cmd
}

// Version returns CLI version string.
func Version() string {
	return version.Version
}
