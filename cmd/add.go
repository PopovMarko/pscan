/*
Copyright © 2026 The Pragmatic Programmers LLC
Copyright apply to this codebase.
Check license for detailes.
*/
package cmd

import (
	"fmt"
	"io"
	"os"

	"pragprog.com/rggo/cobra/pscan/scan"

	"github.com/spf13/cobra"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:     "add <host_1 ... host_n>",
	Aliases: []string{"a"},
	Short:   "Add new host to list",
	Long:    `Add command adds new host to list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		hostsFile, err := cmd.Flags().GetString("file")
		if err != nil {
			return err
		}
		return addAction(os.Stdout, hostsFile, args)
	},
}

func init() {
	hostsCmd.AddCommand(addCmd)
}

func addAction(w io.Writer, file string, args []string) error {
	hl := &scan.HostList{}
	if err := hl.Load(file); err != nil {
		return nil
	}
	for _, h := range args {
		if err := hl.Add(h); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "Host %s added to list\n", h); err != nil {
			return err
		}
	}
	return hl.Save(file)
}
