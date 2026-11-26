/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cli

import (
	"github.com/Sao-Ali/vetch/internal/cli/cluster"
	"github.com/spf13/cobra"
)

func RootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vetch",
		Short: "Vetch is a Kubernetes-native platform for managing virtual AI inference infrastructure.",
	}

	cmd.AddCommand(
		cluster.ClusterCmd(),
	)

	return cmd
}
