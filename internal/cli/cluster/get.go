/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import "github.com/spf13/cobra"

func GetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Check cluster status.",
	}

	cmd.AddCommand(
		DemoCmd(),
	)

	return cmd
}
