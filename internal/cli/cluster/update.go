package cluster

import (
	"fmt"
	"reflect"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/apimachinery/pkg/types"
)

func UpdateCmd(flags *ClusterFlags) *cobra.Command {
	var workers, cpuMillis, contextTokens int32
	var memory string
	cmd := &cobra.Command{
		Use: "update NAME", Short: "Update managed worker count or limits", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			changed := cmd.Flags().Changed("workers") || cmd.Flags().Changed("worker-cpu-millis") ||
				cmd.Flags().Changed("worker-memory") || cmd.Flags().Changed("context-tokens")
			if !changed {
				return fmt.Errorf("specify at least one worker setting to update")
			}
			k8sCli, namespace, err := k8sClient(*flags.Kubeconfig, *flags.Namespace)
			if err != nil {
				return err
			}
			vic := &v1alpha1.VirtualInferenceCluster{}
			lookup := types.NamespacedName{Namespace: namespace, Name: args[0]}
			if err := k8sCli.Get(cmd.Context(), lookup, vic); err != nil {
				return fmt.Errorf("get cluster %s/%s: %w", namespace, args[0], err)
			}
			if vic.Spec.Worker == nil || vic.Spec.VM == nil || vic.Spec.WorkersPerVM == nil {
				return fmt.Errorf("cluster %s/%s has no managed workers", namespace, args[0])
			}
			before := vic.Spec.DeepCopy()
			if err := applyWorkerUpdate(vic, cmd, workers, cpuMillis, memory, contextTokens); err != nil {
				return err
			}
			if reflect.DeepEqual(before, &vic.Spec) {
				_, err = fmt.Fprintf(cmd.OutOrStdout(), "Cluster %s/%s already has those worker settings\n", namespace, args[0])
				return err
			}
			if err := k8sCli.Update(cmd.Context(), vic); err != nil {
				return fmt.Errorf("update cluster %s/%s: %w", namespace, args[0], err)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Updated cluster %s/%s; wait for the new generation to become ready\n", namespace, args[0])
			return err
		},
	}
	cmd.Flags().Int32Var(&workers, "workers", 0, "Number of managed workers (1-16)")
	cmd.Flags().Int32Var(&cpuMillis, "worker-cpu-millis", 0, "CPU limit per worker")
	cmd.Flags().StringVar(&memory, "worker-memory", "", "Memory limit per worker (for example 2Gi)")
	cmd.Flags().Int32Var(&contextTokens, "context-tokens", 0, "Context size per worker")
	return cmd
}

func applyWorkerUpdate(vic *v1alpha1.VirtualInferenceCluster, cmd *cobra.Command, workers, cpuMillis int32, memory string, contextTokens int32) error {
	if cmd.Flags().Changed("workers") {
		if workers < 1 || workers > 16 {
			return fmt.Errorf("--workers must be between 1 and 16")
		}
		*vic.Spec.WorkersPerVM = workers
	}
	worker := vic.Spec.Worker
	if cmd.Flags().Changed("worker-cpu-millis") {
		if cpuMillis < 100 || cpuMillis > 64000 {
			return fmt.Errorf("--worker-cpu-millis must be between 100 and 64000")
		}
		worker.CPUMillis = cpuMillis
	}
	if cmd.Flags().Changed("worker-memory") {
		quantity, err := resource.ParseQuantity(memory)
		if err != nil || quantity.Sign() <= 0 || quantity.Value() < 134217728 {
			return fmt.Errorf("--worker-memory must be at least 128Mi")
		}
		worker.MemoryBytes = quantity.Value()
	}
	if cmd.Flags().Changed("context-tokens") {
		if contextTokens < 256 || contextTokens > 2048 {
			return fmt.Errorf("--context-tokens must be between 256 and 2048")
		}
		worker.ContextTokens = contextTokens
	}
	return nil
}
