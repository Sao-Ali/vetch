/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cli

import (
	cluster "github.com/Sao-Ali/vetch/internal/cli/cluster"
	cobra "github.com/spf13/cobra"
)

type GlobalFlags struct {
	Kubeconfig string
	Namespace  string
}

func RootCmd() *cobra.Command {
	gflgs := &GlobalFlags{}

	cmd := &cobra.Command{
		Use:   "vetch",
		Short: "Vetch is a Kubernetes-native platform for managing virtual AI inference infrastructure.",
	}

	cmd.PersistentFlags().StringVar(&gflgs.Kubeconfig, "kubeconfig", "", "Path to Kubeconfig file")
	cmd.PersistentFlags().StringVar(&gflgs.Namespace, "namespace", "", "Kubernetes namespace")

	cmd.AddCommand(
		cluster.ClusterCmd(&gflgs.Kubeconfig, &gflgs.Namespace),
	)

	return cmd
}
