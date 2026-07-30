package cmd

import (
	"fmt"

	"github.com/samlitowitz/sqlimux/internal"
	"github.com/spf13/cobra"
)

func Version() *cobra.Command {
	return &cobra.Command{
		Use:           "version",
		Short:         "Print version information and quit",
		Long:          "Print version information and quit",
		SilenceErrors: true,
		SilenceUsage:  true,
		Run: func(*cobra.Command, []string) {
			fmt.Println(internal.Version())
		},
	}
}
