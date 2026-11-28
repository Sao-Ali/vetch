/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import (
	"os"

	"github.com/spf13/cobra"
)

type CreateFlags struct {
	Name         string
	Model        string
	VMs          int32
	WorkersPerVM int32
	CPUs         int32
	Memory       string
}

func CreateCmd(clstr_flgs *ClusterFlags) *cobra.Command {
	flgs := &CreateFlags{}

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an inference cluster.",
		Args:  cobra.ExactArgs(1), // for Name
		// RunE: func ...
	}

	// cmd.Flags().TypeVar() (TypeVarP() if need short hand)
	// arguments: flag member, command name, default, description
	cmd.Flags().StringVar(&flgs.Model, "model", "", "Model used for inference")
	cmd.Flags().Int32Var(&flgs.VMs, "vms", 1, "Number of virtual machines needed")
	cmd.Flags().Int32Var(&flgs.WorkersPerVM, "workers-per-vm", 2, "Number of inference workers per VM")
	cmd.Flags().Int32Var(&flgs.CPUs, "cpu", 2, "Number of CPUs per VM")
	cmd.Flags().StringVar(&flgs.Memory, "memory", "8Gi", "VM memory allocation")

	// make model flag required, exit with error if its not included
	if err := cmd.MarkFlagRequired("model"); err != nil {
		os.Exit(1)
	}

	return cmd
}
