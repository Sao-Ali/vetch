package cluster

import (
	"context"
	"fmt"
	"time"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/watch"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func WaitCmd(flags *ClusterFlags) *cobra.Command {
	var timeout time.Duration
	cmd := &cobra.Command{
		Use: "wait NAME", Short: "Wait for a cluster to become available", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if timeout <= 0 {
				return fmt.Errorf("--timeout must be positive")
			}
			k8sCli, namespace, err := k8sClient(*flags.Kubeconfig, *flags.Namespace)
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()
			if err := waitForReady(ctx, k8sCli, namespace, args[0]); err != nil {
				return fmt.Errorf("wait for cluster %s/%s: %w", namespace, args[0], err)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Cluster %s/%s is ready\n", namespace, args[0])
			return err
		},
	}
	cmd.Flags().DurationVar(&timeout, "timeout", 10*time.Minute, "Maximum time to wait")
	return cmd
}

func clusterReady(vic *v1alpha1.VirtualInferenceCluster) bool {
	available := meta.FindStatusCondition(vic.Status.Conditions, "Available")
	if available == nil || available.Status != metav1.ConditionTrue || available.ObservedGeneration != vic.Generation {
		return false
	}
	if vic.Spec.Worker == nil {
		return true
	}
	workers := meta.FindStatusCondition(vic.Status.Conditions, "WorkersReady")
	return workers != nil && workers.Status == metav1.ConditionTrue && workers.ObservedGeneration == vic.Generation &&
		vic.Status.AppliedGeneration == vic.Generation && vic.Status.ReadyWorkers > 0
}

func waitForReady(ctx context.Context, k8sCli client.WithWatch, namespace, name string) error {
	lookup := types.NamespacedName{Namespace: namespace, Name: name}
	for {
		vic := &v1alpha1.VirtualInferenceCluster{}
		if err := k8sCli.Get(ctx, lookup, vic); err != nil {
			return err
		}
		if clusterReady(vic) {
			return nil
		}
		stream, err := k8sCli.Watch(ctx, &v1alpha1.VirtualInferenceClusterList{}, &client.ListOptions{
			Namespace: namespace, FieldSelector: fields.OneTermEqualSelector("metadata.name", name),
			Raw: &metav1.ListOptions{ResourceVersion: vic.ResourceVersion},
		})
		if err != nil {
			return err
		}
		closed := false
		for !closed {
			select {
			case <-ctx.Done():
				stream.Stop()
				return ctx.Err()
			case event, ok := <-stream.ResultChan():
				if !ok {
					closed = true
					break
				}
				if event.Type == watch.Error {
					stream.Stop()
					return fmt.Errorf("kubernetes watch failed: %v", event.Object)
				}
				if event.Type == watch.Deleted {
					stream.Stop()
					return fmt.Errorf("cluster was deleted")
				}
				current, ok := event.Object.(*v1alpha1.VirtualInferenceCluster)
				if ok && current.Name == name && current.Namespace == namespace && clusterReady(current) {
					stream.Stop()
					return nil
				}
			}
		}
		stream.Stop()
	}
}
