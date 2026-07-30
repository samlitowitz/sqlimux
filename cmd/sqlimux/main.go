package main

import (
	"os"

	"github.com/samlitowitz/sqlimux/cmd/sqlimux/cmd"
)

func main() {
	rootCmd := cmd.Root()
	versionCmd := cmd.Version()

	rootCmd.AddCommand(versionCmd)

	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
