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

	"github.com/spf13/cobra"
	"pragprog.com/rggo/cobra/pscan/scan"
)

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:     "delete <host_1 ... host_n>",
	Aliases: []string{"d"},
	Short:   "delete hosts from list",
	Long:    `delete hosts from list`,
	RunE: func(cmd *cobra.Command, args []string) error {
		hostFile, err := cmd.Flags().GetString("file")
		if err != nil {
			return err
		}
		return deleteAction(os.Stdout, hostFile, args)
	},
}

func init() {
	hostsCmd.AddCommand(deleteCmd)
}

func deleteAction(w io.Writer, file string, args []string) error {
	hl := &scan.HostList{}
	if err := hl.Load(file); err != nil {
		return err
	}
	for _, h := range args {
		if err := hl.Remove(h); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(w, "Host %s deleted from list\n", h); err != nil {
			return err
		}
	}
	return hl.Save(file)
}
