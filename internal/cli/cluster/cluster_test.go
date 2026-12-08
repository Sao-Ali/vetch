package cluster

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	"github.com/Sao-Ali/vetch/internal/modelcatalog"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/watch"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
)

const guestMemory = "4Gi"
const guestImage = "guest"

type observingWatchClient struct {
	client.WithWatch
	started chan struct{}
	once    sync.Once
}

func (watcher *observingWatchClient) Watch(ctx context.Context, list client.ObjectList, options ...client.ListOption) (watch.Interface, error) {
	stream, err := watcher.WithWatch.Watch(ctx, list, options...)
	if err == nil {
		watcher.once.Do(func() { close(watcher.started) })
	}
	return stream, err
}

func TestNewClusterManagedWorker(t *testing.T) {
	flags := &CreateFlags{
		Model: "Qwen/Qwen3-0.6B", VMs: 1, WorkersPerVM: 1,
		CPUs: 2, Memory: guestMemory, GuestImage: "vetch-guest:inference",
		ModelFile: "Qwen3-0.6B-Q8_0.gguf", ModelSHA256: strings.Repeat("a", 64),
		WorkerCPU: 1000, WorkerMemory: 2147483648, ContextTokens: 2048,
	}
	vic, err := newCluster("local-inference", flags)
	if err != nil {
		t.Fatal(err)
	}
	if vic.Spec.VM == nil || vic.Spec.Worker == nil || *vic.Spec.Model != flags.Model {
		t.Fatalf("unexpected cluster spec: %+v", vic.Spec)
	}
	if *vic.Spec.VM.GuestImage != flags.GuestImage || vic.Spec.Worker.ModelFile != flags.ModelFile {
		t.Fatalf("guest or worker configuration missing: %+v", vic.Spec)
	}
}

func TestPackagedModelFillsWorkerSpec(t *testing.T) {
	for _, packaged := range modelcatalog.List() {
		if !packaged.Packaged {
			continue
		}
		t.Run(packaged.ID, func(t *testing.T) {
			flags := &CreateFlags{Model: packaged.ID, VMs: 1, WorkersPerVM: 1, CPUs: 2, Memory: guestMemory,
				GuestImage: guestImage, WorkerCPU: packaged.CPUMillis, WorkerMemory: packaged.MemoryBytes,
				ContextTokens: packaged.ContextTokens}
			vic, err := newCluster("example", flags)
			if err != nil {
				t.Fatal(err)
			}
			if vic.Spec.Worker == nil || vic.Spec.Worker.ModelFile != packaged.File || vic.Spec.Worker.ModelSHA256 != packaged.SHA256 {
				t.Fatalf("catalog model did not populate worker: %+v", vic.Spec.Worker)
			}
			flags.VMOnly = true
			vic, err = newCluster("example", flags)
			if err != nil {
				t.Fatal(err)
			}
			if vic.Spec.Worker != nil {
				t.Fatal("VM-only request created a worker")
			}
		})
	}
}

func TestCustomImageModelRequiresExplicitArtifact(t *testing.T) {
	flags := &CreateFlags{Model: "HuggingFaceTB/SmolLM2-360M-Instruct", VMs: 1, WorkersPerVM: 1,
		CPUs: 2, Memory: guestMemory, GuestImage: guestImage, WorkerCPU: 1000,
		WorkerMemory: 2147483648, ContextTokens: 2048}
	if _, err := newCluster("example", flags); err == nil {
		t.Fatal("unpackaged model unexpectedly accepted without an artifact")
	}
	flags.ModelFile = "SmolLM2-360M-Instruct-Q8_0.gguf"
	flags.ModelSHA256 = "c004ac34cce45e03e4452bca472535bc371fcb0d07ae560bba2c57ce4a284b7b"
	vic, err := newCluster("example", flags)
	if err != nil || vic.Spec.Worker == nil {
		t.Fatalf("explicit custom artifact was rejected: %v", err)
	}
}

func TestCreateDryRunDoesNotNeedKubernetes(t *testing.T) {
	kubeconfig, namespace := "/missing/kubeconfig", "preview"
	cmd := ClusterCmd(&kubeconfig, &namespace)
	var output bytes.Buffer
	cmd.SetOut(&output)
	cmd.SetArgs([]string{"create", "example", "--model", "Qwen/Qwen3-0.6B", "--guest-image", guestImage, "--dry-run"})
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "namespace: preview") || !strings.Contains(output.String(), "modelFile: Qwen3-0.6B-Q8_0.gguf") {
		t.Fatalf("unexpected preview: %s", output.String())
	}
}

func TestNewClusterRejectsInvalidInputs(t *testing.T) {
	base := CreateFlags{Model: "m", VMs: 1, WorkersPerVM: 1, CPUs: 2, Memory: guestMemory, GuestImage: guestImage}
	cases := []struct {
		name   string
		change func(*CreateFlags)
	}{
		{"multiple VMs", func(f *CreateFlags) { f.VMs = 2 }},
		{"missing guest image", func(f *CreateFlags) { f.GuestImage = "" }},
		{"bad memory", func(f *CreateFlags) { f.Memory = "0" }},
		{"missing model hash", func(f *CreateFlags) { f.ModelFile = "model.gguf" }},
		{"worker without VM", func(f *CreateFlags) { f.VMs = 0; f.ModelFile = "model.gguf"; f.ModelSHA256 = strings.Repeat("a", 64) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			flags := base
			tc.change(&flags)
			if _, err := newCluster("example", &flags); err == nil {
				t.Fatal("expected invalid configuration to fail")
			}
		})
	}
}

func TestK8sClientNamespace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	config := clientcmdapi.NewConfig()
	const contextName = "test"
	config.Clusters[contextName] = &clientcmdapi.Cluster{Server: "https://127.0.0.1:6443"}
	config.AuthInfos[contextName] = &clientcmdapi.AuthInfo{}
	config.Contexts[contextName] = &clientcmdapi.Context{Cluster: contextName, AuthInfo: contextName, Namespace: "from-config"}
	config.CurrentContext = contextName
	if err := clientcmd.WriteToFile(*config, path); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ override, want string }{
		{"", "from-config"}, {"from-flag", "from-flag"},
	} {
		_, got, err := k8sClient(path, tc.override)
		if err != nil {
			t.Fatal(err)
		}
		if got != tc.want {
			t.Fatalf("namespace = %q; want %q", got, tc.want)
		}
	}
}

func TestClusterCommandsAgainstEnvtest(t *testing.T) {
	assets := os.Getenv("KUBEBUILDER_ASSETS")
	if assets == "" {
		t.Skip("run with make test to provide envtest binaries")
	}
	testEnv := &envtest.Environment{
		BinaryAssetsDirectory: assets,
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "..", "config", "crd", "bases")},
		ErrorIfCRDPathMissing: true,
	}
	config, err := testEnv.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := testEnv.Stop(); err != nil {
			t.Errorf("stop envtest: %v", err)
		}
	})
	path := filepath.Join(t.TempDir(), "config")
	kubeconfig := clientcmdapi.NewConfig()
	const contextName = "test-context"
	kubeconfig.Clusters[contextName] = &clientcmdapi.Cluster{
		Server: config.Host, CertificateAuthorityData: config.CAData,
	}
	kubeconfig.AuthInfos[contextName] = &clientcmdapi.AuthInfo{
		ClientCertificateData: config.CertData, ClientKeyData: config.KeyData,
	}
	kubeconfig.Contexts[contextName] = &clientcmdapi.Context{
		Cluster: contextName, AuthInfo: contextName, Namespace: "default",
	}
	kubeconfig.CurrentContext = contextName
	if err := clientcmd.WriteToFile(*kubeconfig, path); err != nil {
		t.Fatal(err)
	}
	const clusterName = "example"
	const modelID = "Qwen/Qwen3-0.6B"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"create", clusterName, "--model", modelID, "--guest-image", "example/guest"}, "Created cluster default/example"},
		{[]string{"list"}, clusterName},
		{[]string{"update", clusterName, "--workers", "2"}, "Updated cluster default/example"},
		{[]string{"get", clusterName}, modelID},
		{[]string{"delete", clusterName}, "Deleted cluster default/example"},
	} {
		namespace := ""
		cmd := ClusterCmd(&path, &namespace)
		var output bytes.Buffer
		cmd.SetOut(&output)
		cmd.SetErr(&output)
		cmd.SetArgs(tc.args)
		if err := cmd.Execute(); err != nil {
			t.Fatalf("%v: %v; output: %s", tc.args, err, output.String())
		}
		if !strings.Contains(output.String(), tc.want) {
			t.Fatalf("%v output = %q; want %q", tc.args, output.String(), tc.want)
		}
		if tc.args[0] == "update" {
			k8sCli, _, err := k8sClient(path, "")
			if err != nil {
				t.Fatal(err)
			}
			vic := &v1alpha1.VirtualInferenceCluster{}
			if err := k8sCli.Get(t.Context(), types.NamespacedName{Namespace: "default", Name: clusterName}, vic); err != nil {
				t.Fatal(err)
			}
			if *vic.Spec.WorkersPerVM != 2 {
				t.Fatalf("worker count = %d", *vic.Spec.WorkersPerVM)
			}
			waitCtx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			watcher := &observingWatchClient{WithWatch: k8sCli, started: make(chan struct{})}
			waitResult := make(chan error, 1)
			go func() { waitResult <- waitForReady(waitCtx, watcher, "default", clusterName) }()
			select {
			case <-watcher.started:
			case <-waitCtx.Done():
				t.Fatalf("watch did not start: %v", waitCtx.Err())
			}
			vic.Status.AppliedGeneration = vic.Generation
			vic.Status.ReadyWorkers = 2
			vic.Status.Conditions = []metav1.Condition{
				{Type: "Available", Status: metav1.ConditionTrue, Reason: "InferenceReady", ObservedGeneration: vic.Generation, LastTransitionTime: metav1.Now()},
				{Type: "WorkersReady", Status: metav1.ConditionTrue, Reason: "Ready", ObservedGeneration: vic.Generation, LastTransitionTime: metav1.Now()},
			}
			if err := k8sCli.Status().Update(t.Context(), vic); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-waitResult:
				if err != nil {
					t.Fatalf("watch wait failed: %v", err)
				}
			case <-waitCtx.Done():
				t.Fatalf("watch wait timed out: %v", waitCtx.Err())
			}
			cancel()
			waitCmd := ClusterCmd(&path, &namespace)
			var waitOutput bytes.Buffer
			waitCmd.SetOut(&waitOutput)
			waitCmd.SetErr(&waitOutput)
			waitCmd.SetArgs([]string{"wait", clusterName, "--timeout", "5s"})
			if err := waitCmd.Execute(); err != nil {
				t.Fatalf("wait: %v; output: %s", err, waitOutput.String())
			}
			if !strings.Contains(waitOutput.String(), "is ready") {
				t.Fatalf("wait output: %s", waitOutput.String())
			}
		}
	}
}
