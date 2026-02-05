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

// scanCmd represents the scan command
var scanCmd = &cobra.Command{
	Use:     "scan -p <port_1 ... port_n>",
	Aliases: []string{"s"},
	Short:   "Start ports scanning",
	Long:    ``,
	RunE: func(cmd *cobra.Command, args []string) error {
		hostsFile, err := cmd.Flags().GetString("file")
		if err != nil {
			return err
		}
		ports, err := cmd.Flags().GetIntSlice("port")
		if err != nil {
			return err
		}

		return scanAction(os.Stdout, hostsFile, ports)

	},
}

func init() {
	rootCmd.AddCommand(scanCmd)
	scanCmd.Flags().IntSliceP("port", "p", []int{80, 433, 22}, "Ports to scan")
}

func scanAction(w io.Writer, file string, ports []int) error {
	hl := &scan.HostList{}
	if err := hl.Load(file); err != nil {
		return err
	}
	res := scan.Run(hl, ports)

	return printResults(w, res)
}

func printResults(w io.Writer, res []scan.Results) error {
	message := ""
	for _, r := range res {
		message += fmt.Sprintf("%s", r.Host)
		if r.NoFound {
			message += "  host not found\n\n"
			continue
		}
		message += "\n"
		for _, p := range r.PortSates {
			message += fmt.Sprintf("Port: %d is %s\n", p.Port, p.Open)
		}
		message += "\n"
	}
	_, err := fmt.Fprint(w, message)
	return err
}
