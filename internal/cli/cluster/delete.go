package cluster

import (
	"fmt"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	cobra "github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type DeleteFlags struct {
	*ClusterFlags
	Name string
}

func DeleteCmd(clstrFlgs *ClusterFlags) *cobra.Command {
	flgs := &DeleteFlags{
		ClusterFlags: clstrFlgs,
	}

	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete cluster",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			flgs.Name = args[0]
			return runDelete(cmd, flgs)
		},
	}

	return cmd
}

func runDelete(cmd *cobra.Command, dltFlgs *DeleteFlags) error {
	k8sCli, namespace, err := k8sClient(*dltFlgs.Kubeconfig, *dltFlgs.Namespace)
	if err != nil {
		return err
	}

	vic := &v1alpha1.VirtualInferenceCluster{
		ObjectMeta: metav1.ObjectMeta{
			Name:      dltFlgs.Name,
			Namespace: namespace,
		},
	}

	if err := k8sCli.Delete(cmd.Context(), vic); err != nil {
		return fmt.Errorf("delete cluster %s/%s: %w", namespace, dltFlgs.Name, err)
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Deleted cluster %s/%s\n", namespace, dltFlgs.Name)
	return err
}
