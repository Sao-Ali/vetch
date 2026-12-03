/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import (
	"fmt"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	cobra "github.com/spf13/cobra"
	client "sigs.k8s.io/controller-runtime/pkg/client"
)

type ListFlags struct {
	*ClusterFlags
}

func ListCmd(clstrFlgs *ClusterFlags) *cobra.Command {
	flgs := &ListFlags{
		ClusterFlags: clstrFlgs,
	}

	cmd := &cobra.Command{
		Use:   "list",
		Short: "View clusters.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runList(cmd, flgs)
		},
	}

	return cmd
}

func runList(cmd *cobra.Command, lstFlgs *ListFlags) error {
	k8sCli, err := k8sClient(*lstFlgs.Kubeconfig)
	if err != nil {
		return err
	}

	// construct list of clusters

	var vicList v1alpha1.VirtualInferenceClusterList
	if err := k8sCli.List(cmd.Context(), &vicList, client.InNamespace(*lstFlgs.Namespace)); err != nil {
		return err
	}

	// check if there are no clusters
	if len(vicList.Items) == 0 {
		fmt.Println("No clusters found.")
		return nil
	}

	// print clusters
	for _, clstr := range vicList.Items {
		fmt.Print(cmd.OutOrStdout(), clstr.Name)
	}

	return nil
}
