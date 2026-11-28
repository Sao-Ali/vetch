/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import "github.com/spf13/cobra"

func ListCmd(clstr_flgs *ClusterFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "View clusters.",
	}

	return cmd
}
