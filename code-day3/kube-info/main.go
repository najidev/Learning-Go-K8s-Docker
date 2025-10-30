// Package main: Kube-Info testing
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	v1 "k8s.io/api/core/v1"                       // Kubernetes core API types (Pods, ConfigMaps, etc.)
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1" // Meta types (ObjectMeta, ListOptions, etc.)
	"k8s.io/client-go/kubernetes"                 // Main Kubernetes client
	"k8s.io/client-go/tools/clientcmd"            // Loads kubeconfig files
)

func main() {
    // Default kubeconfig
    home, _ := os.UserHomeDir() // Finds the current user’s home directory
    kubeconfig := flag.String("kubeconfig", filepath.Join(home, ".kube", "config"), "path to kubeconfig file") // Builds the default kubeconfig path ~/.kube/config
    flag.Parse()

    // Load config
    config, err := clientcmd.BuildConfigFromFlags("", *kubeconfig) // config contains server URL, certificates, and authentication tokens
    if err != nil {
        panic(err.Error()) // If it fails (e.g., kubeconfig not found), the program stops (panic)
    }

    // Create clientset
    clientset, err := kubernetes.NewForConfig(config)
    /*
        clientset: the main client object we'll use to talk to Kubernetes
        It gives us access to resources like Pods, ConfigMaps, Deployments, etc.
    */
    if err != nil {
        panic(err.Error())
    }

    // List pods
    pods, err := clientset.CoreV1().Pods("default").List(context.TODO(), metav1.ListOptions{})
    /*
        CoreV1() → core API group (v1).
        Pods("default") → working with Pods in the default namespace.
        List(...) → retrieves all pods.
    */
    if err != nil {
        panic(err.Error())
    }

    fmt.Println("Pods in default namespace:")
    for _, pod := range pods.Items {
        fmt.Printf(" - %s (%s)\n", pod.Name, pod.Status.Phase)
        /*
            pod.Name → pod’s name.
            pod.Status.Phase → current state (Pending, Running, Succeeded, Failed, etc.).
        */
    }

    // Create a ConfigMap
    configMap := &v1.ConfigMap{
        ObjectMeta: metav1.ObjectMeta{
            Name: "demo-config",
        },
        Data: map[string]string{
            "app.name": "kube-info",
            "env":      "dev",
        },
        /*
            Defines a new ConfigMap object in memory:
            - ObjectMeta.Name → name = demo-config.
            - Data → key-value pairs to store inside the ConfigMap.
        */
    }

    _, err = clientset.CoreV1().ConfigMaps("default").Create(context.TODO(), configMap, metav1.CreateOptions{})
    if err != nil {
        fmt.Println("Error creating ConfigMap:", err)
    } else {
        fmt.Println("ConfigMap created: demo-config")
    }
    /*
        Creates the ConfigMap in the cluster inside the default namespace.
        If it already exists, we'll get an error.
        Otherwise, it prints success.
    */
}