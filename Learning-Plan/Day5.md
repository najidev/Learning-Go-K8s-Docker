# Day 5 – Cluster Networking (Calico)

🎯 **Goal:** Understand Kubernetes networking model and how Calico implements it.

---

## 📚 Resources
- 📖 [Kubernetes Networking Overview](https://kubernetes.io/docs/concepts/cluster-administration/networking/)
- 📖 [Calico Docs](https://docs.tigera.io/calico/latest/about/about-calico)
- 🎥 [Kubernetes Networking Explained](https://www.youtube.com/watch?v=J8jAzqbXxjE)

---

## 🛠 Steps

### Step 1 – Deploy cluster with Calico CNI

If using **k3s**, Calico can replace the default flannel CNI.  
For testing, you can also use **kind** (Kubernetes in Docker).

**Option A: kind + Calico**
```bash
cat <<EOF | kind create cluster --name calico-demo --config=-
kind: Cluster
apiVersion: kind.x-k8s.io/v1alpha4
nodes:
- role: control-plane
- role: worker
networking:
  disableDefaultCNI: true
EOF
```

# Install Calico
```bash
kubectl apply -f https://raw.githubusercontent.com/projectcalico/calico/v3.27.0/manifests/calico.yaml
```

**Option B: k3s with Calico**
```bash
curl -sfL https://get.k3s.io | INSTALL_K3S_EXEC="--flannel-backend=none --disable-network-policy" sh -
kubectl apply -f https://raw.githubusercontent.com/projectcalico/calico/v3.27.0/manifests/calico.yaml
```

Verify Calico pods:
```bash
kubectl get pods -n kube-system | grep calico
```

### Step 2 – Inspect pod IPs and services

Check Pod IPs:
```bash
kubectl get pods -o wide
```

Check Service cluster IPs:
```bash
kubectl get svc -o wide
```

### Step 3 – Test pod-to-pod connectivity

Deploy two pods (`nginx` and `curl`).

**nginx pod + service**
```bash
kubectl run nginx --image=nginx --restart=Never --port=80
kubectl expose pod nginx --port=80 --name=nginx-svc
```

**curl pod**

```bash
kubectl run curl --image=radial/busyboxplus:curl -i --tty --restart=Never
```

Inside the curl pod, test:

```bash
# Get Pod IP of nginx
kubectl get pod nginx -o wide

# From curl pod shell:
curl http://<nginx-pod-ip>
curl http://nginx-svc
```

Expected:
- Direct Pod IP curl should work.
- Service DNS (`nginx-svc`) should resolve and work.

### Step 4 – Explore Calico features (optional)

Check Calico CRDs installed:
```bash
kubectl get crds | grep calico
```
Check Calico nodes:
```bash
kubectl get nodes -o wide
```
Try applying a Calico NetworkPolicy (deny all traffic) to see it in action:
```yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: deny-all
  namespace: default
spec:
  podSelector: {}
  policyTypes:
  - Ingress
```

Apply:
```bash
kubectl apply -f deny-all.yaml
```

Now try curling `nginx` again - it should fail.

# 💻 Project

1. Deploy nginx pod + service.
2. Deploy a curl pod to test connections.
3. Verify:
    - Pod-to-Pod connectivity.
    - Pod-to-Service connectivity.
    - DNS resolution.