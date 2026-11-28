/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import "github.com/spf13/cobra"

func GetCmd(clstr_flgs *ClusterFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Check cluster status.",
		Args:  cobra.ExactArgs(1),
	}

	return cmd
}
