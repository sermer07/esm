package cmd

import (
	"fmt"
	"os"

	"github.com/sermer07/esm/internal"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "esm",
	Short: "Easy Snippet Manager",
	Long:  "Easy Snippet Manager https://github.com/sermer07/esm",
	Run: func(cmd *cobra.Command, args []string) {
		internal.Select()
	},
}

func Execute() {
	rootCmd.AddCommand(add)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
