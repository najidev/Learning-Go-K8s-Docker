# Kubernetes Commands Cheatsheet

## Cluster Info
```bash
kubectl cluster-info            # Show cluster info
kubectl get nodes               # List all nodes
kubectl get pods -A             # List all pods in all namespaces
kubectl describe node <name>    # Node details
```

## Pods
```bash
kubectl get pods                # List pods
kubectl describe pod <pod>      # Describe pod
kubectl logs <pod>              # View logs
kubectl exec -it <pod> -- bash  # Open shell in pod
```

## Deployments
```bash
kubectl get deployments
kubectl create deployment <name> --image=<image>
kubectl scale deployment <name> --replicas=3
kubectl rollout status deployment <name>
kubectl rollout undo deployment <name>
```

## Services
```bash
kubectl get svc
kubectl expose deployment <name> --type=NodePort --port=80
```

## ConfigMaps & Secrets
```bash
kubectl create configmap my-config --from-literal=key=value
kubectl create secret generic my-secret --from-literal=password=1234
```

## CRDs
```bash
kubectl get crd
kubectl describe crd <name>
```

## Namespaces
```bash
kubectl get ns
kubectl create ns dev
kubectl config set-context --current --namespace=dev
```

## Apply & Delete
```bash
kubectl apply -f manifest.yaml
kubectl delete -f manifest.yaml
```
