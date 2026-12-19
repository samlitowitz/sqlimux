package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime/pprof"

	"github.com/samlitowitz/sqlimux/internal"
	"github.com/samlitowitz/sqlimux/internal/targets"
	"github.com/spf13/cobra"
)

const (
	CPUProfileFlag    = "cpuprofile"
	HaltOnFailureFlag = "halt-on-failure"
	TargetsFlag       = "targets"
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

			cpuProfileFile, err := self.Flags().GetString(CPUProfileFlag)
			if err != nil {
				return err
			}

			if cpuProfileFile != "" {
				cpuF, err := os.Create(cpuProfileFile)
				if err != nil {
					log.Fatal(fmt.Errorf("failed to create CPU profile: %v", err))
				}
				_ = pprof.StartCPUProfile(cpuF)
				defer pprof.StopCPUProfile()
			}

			haltOnFailure, err := self.Flags().GetBool(HaltOnFailureFlag)
			if err != nil {
				return err
			}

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
			executor := internal.NewQueryExecutor(*targetsCfg, internal.WithHaltOnFailure(haltOnFailure))

			return executor.Execute(ctx, string(sqlString), os.Stdout)
		},
	}

	rootCmd.PersistentFlags().String(CPUProfileFlag, "", "file to write CPU profile to, no profiling is conducted if empty")
	rootCmd.Flags().Bool(HaltOnFailureFlag, false, "when true, halt process if any error occurs, defaults to true")
	rootCmd.Flags().String(TargetsFlag, "", "targets file, see schema definition at https://github.com/samlitowitz/sqlimux/blob/master/assets/schema/targets.json")
	if err := rootCmd.MarkFlagRequired(TargetsFlag); err != nil {
		panic(err)
	}

	return rootCmd
}
