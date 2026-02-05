/*
Copyright © 2026 The Pragmatic Programmers LLC
Copyright apply to this codebase.
Check license for detailes.
*/
package cmd

import (
	// "fmt"

	"github.com/spf13/cobra"
)

// hostsCmd represents the hosts command
var hostsCmd = &cobra.Command{
	Use:   "hosts [command]",
	Short: "Manage hosts",
	Long:  ``,
}

func init() {
	rootCmd.AddCommand(hostsCmd)

}
