package cluster

import (
	"cmp"
	"fmt"
	"slices"
	"text/tabwriter"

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
	k8sCli, namespace, err := k8sClient(*lstFlgs.Kubeconfig, *lstFlgs.Namespace)
	if err != nil {
		return err
	}

	var vicList v1alpha1.VirtualInferenceClusterList
	if err := k8sCli.List(cmd.Context(), &vicList, client.InNamespace(namespace)); err != nil {
		return fmt.Errorf("list clusters in namespace %s: %w", namespace, err)
	}

	if len(vicList.Items) == 0 {
		_, err := fmt.Fprintln(cmd.OutOrStdout(), "No clusters found")
		return err
	}

	slices.SortFunc(vicList.Items, func(a, b v1alpha1.VirtualInferenceCluster) int { return cmp.Compare(a.Name, b.Name) })
	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "NAME\tMODEL\tVMS\tREADY WORKERS\tAVAILABLE"); err != nil {
		return err
	}
	for i := range vicList.Items {
		clstr := &vicList.Items[i]
		if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\n", clstr.Name, model(clstr), vmCount(clstr), clstr.Status.ReadyWorkers, available(clstr)); err != nil {
			return err
		}
	}
	return w.Flush()
}
