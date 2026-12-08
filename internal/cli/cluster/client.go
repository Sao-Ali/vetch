/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import (
	"fmt"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func k8sClient(kubeconfig, namespace string) (client.WithWatch, string, error) {
	rules := clientcmd.NewDefaultClientConfigLoadingRules()
	if kubeconfig != "" {
		rules.ExplicitPath = kubeconfig
	}
	config := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(rules, &clientcmd.ConfigOverrides{})
	selectedNamespace, _, err := config.Namespace()
	if err != nil {
		return nil, "", fmt.Errorf("read kubeconfig namespace: %w", err)
	}
	if namespace != "" {
		selectedNamespace = namespace
	}
	cfg, err := config.ClientConfig()
	if err != nil {
		return nil, "", fmt.Errorf("read kubeconfig: %w", err)
	}
	scheme := runtime.NewScheme()
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		return nil, "", fmt.Errorf("register Vetch API: %w", err)
	}
	k8sCli, err := client.NewWithWatch(cfg, client.Options{Scheme: scheme})
	if err != nil {
		return nil, "", fmt.Errorf("create Kubernetes client: %w", err)
	}
	return k8sCli, selectedNamespace, nil
}
