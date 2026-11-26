/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import "github.com/spf13/cobra"

func DeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete cluster",
	}

	cmd.AddCommand(
		DemoCmd(),
	)

	return cmd
}
