package cluster

import (
	"encoding/hex"
	"fmt"
	"strings"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	"github.com/Sao-Ali/vetch/internal/modelcatalog"
	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"
)

type CreateFlags struct {
	*ClusterFlags
	Model                string
	VMs                  int32
	WorkersPerVM         int32
	CPUs                 int32
	Memory               string
	GuestImage           string
	ModelFile            string
	ModelSHA256          string
	WorkerCPU            int32
	WorkerMemory         int64
	ContextTokens        int32
	WorkerMemoryQuantity string
	VMOnly               bool
	DryRun               bool
}

func CreateCmd(flags *ClusterFlags) *cobra.Command {
	flgs := &CreateFlags{ClusterFlags: flags}
	cmd := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a virtual inference cluster",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			workerLimitsChanged := cmd.Flags().Changed("worker-cpu-millis") || cmd.Flags().Changed("worker-memory-bytes") ||
				cmd.Flags().Changed("worker-memory") || cmd.Flags().Changed("context-tokens")
			if flgs.VMOnly && workerLimitsChanged {
				return fmt.Errorf("--vm-only cannot be combined with worker limits")
			}
			if profile, found := modelcatalog.Find(strings.TrimSpace(flgs.Model)); found {
				if !cmd.Flags().Changed("worker-cpu-millis") {
					flgs.WorkerCPU = profile.CPUMillis
				}
				if !cmd.Flags().Changed("worker-memory-bytes") {
					flgs.WorkerMemory = profile.MemoryBytes
				}
				if !cmd.Flags().Changed("context-tokens") {
					flgs.ContextTokens = profile.ContextTokens
				}
			} else if flgs.ModelFile == "" && workerLimitsChanged {
				return fmt.Errorf("worker limits require a catalog model or --model-file and --model-sha256")
			}
			vic, err := newCluster(args[0], flgs)
			if err != nil {
				return err
			}
			if flgs.DryRun {
				vic.APIVersion = v1alpha1.GroupVersion.String()
				vic.Kind = "VirtualInferenceCluster"
				vic.Namespace = *flgs.Namespace
				data, err := yaml.Marshal(vic)
				if err != nil {
					return fmt.Errorf("render cluster: %w", err)
				}
				_, err = cmd.OutOrStdout().Write(data)
				return err
			}
			k8sCli, namespace, err := k8sClient(*flgs.Kubeconfig, *flgs.Namespace)
			if err != nil {
				return err
			}
			vic.Namespace = namespace
			if err := k8sCli.Create(cmd.Context(), vic); err != nil {
				return fmt.Errorf("create cluster %s/%s: %w", namespace, vic.Name, err)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "Created cluster %s/%s\n", namespace, vic.Name)
			return err
		},
	}
	cmd.Flags().StringVar(&flgs.Model, "model", "", "Model identifier used for inference")
	cmd.Flags().Int32Var(&flgs.VMs, "vms", 1, "Number of VMs (0 or 1)")
	cmd.Flags().Int32Var(&flgs.WorkersPerVM, "workers-per-vm", 1, "Number of workers per VM")
	cmd.Flags().Int32Var(&flgs.WorkersPerVM, "workers", 1, "Number of workers per VM")
	cmd.Flags().Int32Var(&flgs.CPUs, "cpu", 2, "Guest vCPUs")
	cmd.Flags().StringVar(&flgs.Memory, "memory", "4Gi", "Guest memory")
	cmd.Flags().StringVar(&flgs.GuestImage, "guest-image", "", "Bootable containerDisk image (required for one VM)")
	cmd.Flags().StringVar(&flgs.ModelFile, "model-file", "", "Packaged GGUF file; enables managed workers")
	cmd.Flags().StringVar(&flgs.ModelSHA256, "model-sha256", "", "SHA256 of packaged model file")
	cmd.Flags().Int32Var(&flgs.WorkerCPU, "worker-cpu-millis", 1000, "CPU limit per managed worker")
	cmd.Flags().Int64Var(&flgs.WorkerMemory, "worker-memory-bytes", 2147483648, "Memory limit per managed worker")
	cmd.Flags().StringVar(&flgs.WorkerMemoryQuantity, "worker-memory", "", "Memory limit per managed worker (for example 2Gi)")
	cmd.Flags().Int32Var(&flgs.ContextTokens, "context-tokens", 2048, "Context size per managed worker")
	cmd.Flags().BoolVar(&flgs.VMOnly, "vm-only", false, "Boot a VM without managed inference workers")
	cmd.Flags().BoolVar(&flgs.DryRun, "dry-run", false, "Print the cluster resource without creating it")
	_ = cmd.MarkFlagRequired("model")
	return cmd
}

func newCluster(name string, flgs *CreateFlags) (*v1alpha1.VirtualInferenceCluster, error) {
	if flgs.VMs < 0 || flgs.VMs > 1 {
		return nil, fmt.Errorf("--vms must be 0 or 1")
	}
	if flgs.VMs == 1 && flgs.GuestImage == "" {
		return nil, fmt.Errorf("--guest-image is required when --vms=1")
	}
	if flgs.VMs == 1 && (flgs.CPUs < 1 || flgs.WorkersPerVM < 1) {
		return nil, fmt.Errorf("--cpu and --workers-per-vm must be positive")
	}
	model := strings.TrimSpace(flgs.Model)
	if model == "" {
		return nil, fmt.Errorf("--model must be nonempty")
	}
	worker, err := resolveWorker(flgs, model)
	if err != nil {
		return nil, err
	}
	vic := &v1alpha1.VirtualInferenceCluster{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: v1alpha1.VirtualInferenceClusterSpec{
			VMCount: ptr.To(flgs.VMs), Model: ptr.To(model),
		},
	}
	if flgs.VMs == 1 {
		memory, err := resource.ParseQuantity(flgs.Memory)
		if err != nil || memory.Sign() <= 0 {
			return nil, fmt.Errorf("--memory must be a positive Kubernetes quantity")
		}
		vic.Spec.WorkersPerVM = ptr.To(flgs.WorkersPerVM)
		vic.Spec.VM = &v1alpha1.VirtualInferenceVMTemplate{
			GuestImage: ptr.To(flgs.GuestImage), CPUCores: ptr.To(flgs.CPUs), Memory: &memory,
		}
	}
	vic.Spec.Worker = worker
	return vic, nil
}

func resolveWorker(flgs *CreateFlags, model string) (*v1alpha1.InferenceWorkerTemplate, error) {
	if flgs.VMOnly {
		if flgs.ModelFile != "" || flgs.ModelSHA256 != "" || flgs.WorkerMemoryQuantity != "" {
			return nil, fmt.Errorf("--vm-only cannot be combined with worker configuration")
		}
		return nil, nil
	}
	modelFile, modelSHA256 := modelArtifact(flgs, model)
	if modelFile == "" && modelSHA256 == "" && flgs.WorkerMemoryQuantity != "" {
		return nil, fmt.Errorf("--worker-memory requires a managed model")
	}
	if modelFile == "" && modelSHA256 == "" {
		if flgs.VMs == 1 {
			return nil, fmt.Errorf("model %q is not packaged in the Vetch guest; provide --model-file and --model-sha256 for a custom image, or use --vm-only", model)
		}
		return nil, nil
	}
	if flgs.VMs != 1 || modelFile == "" || modelSHA256 == "" {
		return nil, fmt.Errorf("--model-file requires one VM and --model-sha256")
	}
	workerMemory := flgs.WorkerMemory
	if flgs.WorkerMemoryQuantity != "" {
		quantity, err := resource.ParseQuantity(flgs.WorkerMemoryQuantity)
		if err != nil || quantity.Sign() <= 0 {
			return nil, fmt.Errorf("--worker-memory must be a positive Kubernetes quantity")
		}
		workerMemory = quantity.Value()
	}
	if flgs.WorkersPerVM > 16 || flgs.WorkerCPU < 100 || flgs.WorkerCPU > 64000 || workerMemory < 134217728 || flgs.ContextTokens < 256 || flgs.ContextTokens > 2048 {
		return nil, fmt.Errorf("managed worker limits are invalid")
	}
	decoded, err := hex.DecodeString(modelSHA256)
	if err != nil || len(decoded) != 32 || modelSHA256 != strings.ToLower(modelSHA256) {
		return nil, fmt.Errorf("--model-sha256 must be 64 lowercase hex characters")
	}
	return &v1alpha1.InferenceWorkerTemplate{
		ModelFile: modelFile, ModelSHA256: modelSHA256,
		CPUMillis: flgs.WorkerCPU, MemoryBytes: workerMemory, ContextTokens: flgs.ContextTokens,
	}, nil
}

func modelArtifact(flgs *CreateFlags, model string) (string, string) {
	modelFile, modelSHA256 := flgs.ModelFile, flgs.ModelSHA256
	profile, found := modelcatalog.Find(model)
	if !found || !profile.Packaged || flgs.VMs != 1 {
		return modelFile, modelSHA256
	}
	if modelFile == "" {
		modelFile = profile.File
	}
	if modelSHA256 == "" && modelFile == profile.File {
		modelSHA256 = profile.SHA256
	}
	return modelFile, modelSHA256
}
