package cluster

import cobra "github.com/spf13/cobra"

type ClusterFlags struct {
	Kubeconfig *string
	Namespace  *string
}

func ClusterCmd(kubeconfig *string, namespace *string) *cobra.Command {
	clstr_flgs := &ClusterFlags{
		Kubeconfig: kubeconfig,
		Namespace:  namespace,
	}

	// Create the cluster command
	cmd := &cobra.Command{
		Use:   "cluster",
		Short: "Create and manage virtual inference clusters.",
	}

	// Add child commands
	cmd.AddCommand(CreateCmd(clstr_flgs))
	cmd.AddCommand(GetCmd(clstr_flgs))
	cmd.AddCommand(ListCmd(clstr_flgs))
	cmd.AddCommand(DeleteCmd(clstr_flgs))
	cmd.AddCommand(WaitCmd(clstr_flgs))
	cmd.AddCommand(UpdateCmd(clstr_flgs))

	return cmd
}
