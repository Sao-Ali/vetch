/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import (
	"fmt"
	"os"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	cobra "github.com/spf13/cobra"
	resource "k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ptr "k8s.io/utils/ptr"
)

type CreateFlags struct {
	*ClusterFlags
	Name         string
	Model        string
	VMs          int32
	WorkersPerVM int32
	CPUs         int32
	Memory       string
	GuestImage   string
}

func CreateCmd(clstr_flgs *ClusterFlags) *cobra.Command {
	flgs := &CreateFlags{
		ClusterFlags: clstr_flgs,
	}

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an inference cluster.",
		Args:  cobra.ExactArgs(1), // for Name
		RunE: func(cmd *cobra.Command, args []string) error {
			flgs.Name = args[0]
			return runCreate(cmd, flgs)
		},
	}

	// cmd.Flags().TypeVar() (TypeVarP() if need short hand)
	// arguments: flag member, command name, default, description
	cmd.Flags().StringVar(&flgs.Model, "model", "", "Model used for inference")
	cmd.Flags().Int32Var(&flgs.VMs, "vms", 1, "Number of virtual machines needed")
	cmd.Flags().Int32Var(&flgs.WorkersPerVM, "workers-per-vm", 2, "Number of inference workers per VM")
	cmd.Flags().Int32Var(&flgs.CPUs, "cpu", 2, "Number of CPUs per VM")
	cmd.Flags().StringVar(&flgs.Memory, "memory", "8Gi", "VM memory allocation")
	cmd.Flags().StringVar(&flgs.GuestImage, "guest-image", "quay.io/containerdisks/fedora:latest", "Hard drive for VMs (required for VM > 0)")

	// make model flag required, exit with error if its not included
	if err := cmd.MarkFlagRequired("model"); err != nil {
		fmt.Println("Did not specify a model")
		os.Exit(1)
	}

	return cmd
}

func runCreate(cmd *cobra.Command, flgs *CreateFlags) error {
	// parse memory size
	mem, err := resource.ParseQuantity(flgs.Memory)
	if err != nil {
		os.Exit(1)
	}

	// connect to client
	k8sCli, err := k8sClient(*flgs.Kubeconfig)
	if err != nil {
		os.Exit(1)
	}

	// initialize VIC struct
	vic := &v1alpha1.VirtualInferenceCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      flgs.Name,
			Namespace: *flgs.Namespace,
		},

		Spec: v1alpha1.VirtualInferenceClusterSpec{
			VMCount:      ptr.To(flgs.VMs),
			WorkersPerVM: ptr.To(flgs.WorkersPerVM),
			Model:        ptr.To(flgs.Model),
		},
	}

	// initialize VM template struct
	if flgs.VMs > 0 {
		vic.Spec.VM = &v1alpha1.VirtualInferenceVMTemplate{
			GuestImage: ptr.To(flgs.GuestImage),
			CPUCores:   ptr.To(flgs.CPUs),
			Memory:     &mem,
		}
	}

	// send info to k8s
	// create translates vic struct to JSON
	// context allows ctrl + c concellation
	if err := k8sCli.Create(cmd.Context(), vic); err != nil {
		os.Exit(1)
	}

	return err
}
