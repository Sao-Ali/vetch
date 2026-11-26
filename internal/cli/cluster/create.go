/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import "github.com/spf13/cobra"

type CreateFlags struct {
	Model        string
	VMs          int32
	WorkersPerVM int32
	CPUs         int32
	Memory       string
}

func CreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an inference cluster.",
	}

	cmd.AddCommand(
		DemoCmd(),
	)

	return cmd
}
