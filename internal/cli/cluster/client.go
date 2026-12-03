/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cluster

import (
	"fmt"
	"os"

	v1alpha1 "github.com/Sao-Ali/vetch/api/v1alpha1"
	runtime "k8s.io/apimachinery/pkg/runtime"          // translator
	clientcmd "k8s.io/client-go/tools/clientcmd"       // parser
	client "sigs.k8s.io/controller-runtime/pkg/client" // client
)

func k8sClient(kubeconfig string) (client.Client, error) {
	// parses flags used in commands to build the k8s environment
	cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		fmt.Println("Failed to parse flags")
		os.Exit(1)
	}

	// creates a dictionary that maps between JSON and Go struct
	scheme := runtime.NewScheme()
	if err := v1alpha1.AddToScheme(scheme); err != nil {
		fmt.Println("Failed to define a dictionary")
		os.Exit(1)
	}

	// creates a new client that the commands will be called on
	k8sCli, err := client.New(cfg, client.Options{Scheme: scheme})
	if err != nil {
		fmt.Println("Failed to create client")
		os.Exit(1)
	}

	return k8sCli, nil
}
