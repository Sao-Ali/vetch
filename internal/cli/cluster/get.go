package cluster

import (
	"encoding/json"
	"fmt"
	"text/tabwriter"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	cobra "github.com/spf13/cobra"
	types "k8s.io/apimachinery/pkg/types"
)

type GetFlags struct {
	*ClusterFlags
	Name string
}

func GetCmd(clstrFlgs *ClusterFlags) *cobra.Command {
	var output string
	flgs := &GetFlags{
		ClusterFlags: clstrFlgs,
	}

	cmd := &cobra.Command{
		Use:   "get",
		Short: "Check cluster status.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			flgs.Name = args[0]
			return runGet(cmd, flgs, output)
		},
	}
	cmd.Flags().StringVar(&output, "output", "text", "Output format: text or json")

	return cmd
}

func runGet(cmd *cobra.Command, gtFlgs *GetFlags, output string) error {
	if output != "text" && output != "json" {
		return fmt.Errorf("--output must be text or json")
	}
	k8sCli, namespace, err := k8sClient(*gtFlgs.Kubeconfig, *gtFlgs.Namespace)
	if err != nil {
		return err
	}

	var vic v1alpha1.VirtualInferenceCluster
	lookup := types.NamespacedName{
		Name:      gtFlgs.Name,
		Namespace: namespace,
	}

	if err := k8sCli.Get(cmd.Context(), lookup, &vic); err != nil {
		return fmt.Errorf("get cluster %s/%s: %w", namespace, gtFlgs.Name, err)
	}
	if output == "json" {
		encoder := json.NewEncoder(cmd.OutOrStdout())
		encoder.SetIndent("", "  ")
		return encoder.Encode(vic)
	}
	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "NAME\tNAMESPACE\tMODEL\tVMS\tREADY WORKERS\tAVAILABLE"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%d\t%s\n", vic.Name, vic.Namespace, model(&vic), vmCount(&vic), vic.Status.ReadyWorkers, available(&vic)); err != nil {
		return err
	}
	if err := w.Flush(); err != nil {
		return err
	}
	if vic.Spec.VM == nil || vic.Spec.VM.GuestImage == nil || vic.Spec.VM.CPUCores == nil || vic.Spec.VM.Memory == nil {
		return nil
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Guest image: %s  CPU: %d  Memory: %s\n",
		*vic.Spec.VM.GuestImage, *vic.Spec.VM.CPUCores, vic.Spec.VM.Memory.String()); err != nil {
		return err
	}
	if vic.Spec.Worker == nil || vic.Spec.WorkersPerVM == nil {
		return nil
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "Workers requested: %d  Worker CPU: %dm  Worker memory: %d bytes  Context: %d tokens\n",
		*vic.Spec.WorkersPerVM, vic.Spec.Worker.CPUMillis, vic.Spec.Worker.MemoryBytes, vic.Spec.Worker.ContextTokens)
	return err
}
