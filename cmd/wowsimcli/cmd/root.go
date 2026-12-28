package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/wowsims/forever/sim/errorreport"
)

var rootCmd = &cobra.Command{
	Use:   "wowsimcli",
	Short: "wowsims command line tool",
	Long:  "wowsims command line tool",
}

func Execute(version string) {
	rootCmd.AddCommand(newVersionCommand(version))
	rootCmd.AddCommand(newUpdateCommand(version))
	rootCmd.AddCommand(simCmd)
	rootCmd.AddCommand(decodeLinkCmd)
	rootCmd.AddCommand(simlCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		errorreport.Flush()
		os.Exit(1)
	}
}
