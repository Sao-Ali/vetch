/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import "github.com/spf13/cobra"

func ClusterCmd() *cobra.Command {
	// Create the cluster command
	cmd := &cobra.Command{
		Use:   "cluster",
		Short: "Create and manage virtual inference clusters.",
	}

	// Add child commands
	cmd.AddCommand(
		CreateCmd(),
		ListCmd(),
		GetCmd(),
		DeleteCmd(),
	)

	return cmd
}
