/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import (
	"fmt"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	cobra "github.com/spf13/cobra"
	types "k8s.io/apimachinery/pkg/types"
)

type GetFlags struct {
	*ClusterFlags
	Name string
}

func GetCmd(clstrFlgs *ClusterFlags) *cobra.Command {
	flgs := &GetFlags{
		ClusterFlags: clstrFlgs,
	}

	cmd := &cobra.Command{
		Use:   "get",
		Short: "Check cluster status.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			flgs.Name = args[0]
			return runGet(cmd, flgs)
		},
	}

	return cmd
}

func runGet(cmd *cobra.Command, gtFlgs *GetFlags) error {
	k8sCli, err := k8sClient(*gtFlgs.Kubeconfig)
	if err != nil {
		return err
	}

	var vic v1alpha1.VirtualInferenceCluster
	lookup := types.NamespacedName{
		Name:      gtFlgs.Name,
		Namespace: *gtFlgs.Namespace,
	}

	if err := k8sCli.Get(cmd.Context(), lookup, &vic); err != nil {
		fmt.Println("Failed to get cluster.")
		return err
	}

	fmt.Println(vic.Name)
	fmt.Println(vic.Namespace)
	fmt.Println(*vic.Spec.Model)
	fmt.Println(*vic.Spec.VMCount)
	fmt.Println(*vic.Spec.WorkersPerVM)

	return nil
}
