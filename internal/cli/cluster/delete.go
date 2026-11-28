/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import "github.com/spf13/cobra"

func DeleteCmd(clstr_flgs *ClusterFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete cluster",
		Args:  cobra.ExactArgs(1),
	}

	return cmd
}
