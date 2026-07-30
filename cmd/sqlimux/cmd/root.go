package cmd

import (
	"github.com/spf13/cobra"
)

func Root() *cobra.Command {
	return &cobra.Command{
		Use:           "sqlimux",
		Short:         "SQL IMUX",
		Long:          "SQL IMUX, run the same query across multiple servers and combine the results",
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(*cobra.Command, []string) error {
			return nil
		},
	}
}
