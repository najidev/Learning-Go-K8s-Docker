# Day 3 – Kubernetes Client-Go (with k3s)

🎯 **Goal:** Interact with Kubernetes using Go `client-go` on a local k3s cluster.

---

## 📚 Resources
- 📖 [client-go examples](https://github.com/kubernetes/client-go/tree/master/examples)  
- 📖 [Kubernetes API concepts](https://kubernetes.io/docs/concepts/overview/kubernetes-api/)  
- 📖 [k3s documentation](https://docs.k3s.io/)  
- 📖 [Day 3 - Full Code](../code-day3/)

---

## 🛠 Steps

### Step 1 – Install & start k3s
On Linux:
```bash
curl -sfL https://get.k3s.io | sh -
```
Check cluster status:

```bash
sudo k3s kubectl get nodes
sudo k3s kubectl get pods -A
```

### Step 2 – Configure kubeconfig
By default, k3s stores its kubeconfig at:
```bash
/etc/rancher/k3s/k3s.yaml
```

Copy it to our home for easier access:
```bash
mkdir -p ~/.kube
sudo cp /etc/rancher/k3s/k3s.yaml ~/.kube/config
sudo chown $(id -u):$(id -g) ~/.kube/config
```

Now `kubectl` should work without sudo:
```bash
kubectl get nodes
```

### Step 3 – Create a new Go project
```bash
mkdir kube-info
cd kube-info
go mod init kube-info
```
Install dependencies:
```bash
go get k8s.io/client-go@v0.29.0
go get k8s.io/api@v0.29.0
go get k8s.io/apimachinery@v0.29.0
go mod tidy
```

### Step 4 – Write the Go program
#### main.go
```go
package main

import (
    "context"
    "flag"
    "fmt"
    "os"
    "path/filepath"

    v1 "k8s.io/api/core/v1"                    // Kubernetes core API types (Pods, ConfigMaps, etc.)
    metav1 "k8s.io/apimachinery/pkg/apis/meta/v1" // Meta types (ObjectMeta, ListOptions, etc.)
    "k8s.io/client-go/kubernetes"              // Main Kubernetes client
    "k8s.io/client-go/tools/clientcmd"         // Loads kubeconfig files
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
```

### Step 5 – Run it
```bash
go run main.go
```

Check results:
```bash
kubectl get pods -n default
kubectl get configmaps -n default
kubectl describe configmap demo-config
```
