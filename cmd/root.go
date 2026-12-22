// Package cmd defines the CLI structure
package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "smoosh",
	//revive:disable-next-line:line-length-limit
	Short:         "Smoosh together files from one or more repos into a target directory",
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute function is the entrypoint for the CLI
func Execute() error {
	return rootCmd.Execute()
}
