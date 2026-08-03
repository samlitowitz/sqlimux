package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/samlitowitz/sqlimux/internal"
	"github.com/samlitowitz/sqlimux/internal/targets"
	"github.com/spf13/cobra"
)

const (
	TargetsFlag = "targets"
)

type SQLFileRequiredError struct{}

func (e SQLFileRequiredError) Error() string {
	return "[sql-file-to-execute] argument is required"
}

func Root() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:           "sqlimux sql-file-to-execute",
		Short:         "SQL IMUX",
		Long:          "SQL IMUX, run the same query across multiple servers and combine the results",
		SilenceErrors: false,
		SilenceUsage:  true,
		Args:          cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(self *cobra.Command, args []string) error {
			err := cobra.ExactArgs(1)(self, args)
			if err != nil {
				return SQLFileRequiredError{}
			}
			sqlFile := args[0]

			targetsFile, err := self.Flags().GetString(TargetsFlag)
			if err != nil {
				return err
			}
			targetsCfg, err := targets.FromFile(targetsFile)
			if err != nil {
				return err
			}

			sqlString, err := os.ReadFile(sqlFile)
			if err != nil {
				return fmt.Errorf("failed to load sql file to execute: %w", err)
			}

			ctx := context.Background()
			executor := internal.NewQueryExecutor(*targetsCfg)

			return executor.Execute(ctx, string(sqlString), os.Stdout)
		},
	}
	rootCmd.Flags().String(TargetsFlag, "", "targets file, see schema definition at https://github.com/samlitowitz/sqlimux/blob/master/assets/schema/targets.json")
	if err := rootCmd.MarkFlagRequired(TargetsFlag); err != nil {
		panic(err)
	}

	return rootCmd
}
