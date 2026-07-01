package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "passgen",
	Short: "Generate a password",
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(generateCmd)
}
