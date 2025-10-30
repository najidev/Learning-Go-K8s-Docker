# Day 4 – Kubernetes CRDs (Custom Resource Definitions)

🎯 **Goal:** Learn how to extend Kubernetes by creating and managing CRDs (Custom Resource Definitions) and CRs (Custom Resources).

---

## 📚 Resources
- 📖 [Custom Resources Docs](https://kubernetes.io/docs/concepts/extend-kubernetes/api-extension/custom-resources/)
- 📖 [Kubebuilder Book](https://book.kubebuilder.io/) (advanced but good reference)
- 📖 [Day 4 - Full Code](../code-day4/)

---

## 🛠 Steps

### Step 1 – Create a CRD manifest
We’ll define a new Kubernetes resource type called **Book**.

**`book-crd.yaml`**
```yaml
apiVersion: apiextensions.k8s.io/v1   # API group for defining CRDs (always this)
kind: CustomResourceDefinition        # This object is a CRD
metadata:
  name: books.fj.io                   # Full name of the CRD = <plural>.<group> if you use demo.k8s.io it will require approval

spec:
  group: fj.io                        # API group under which our CRD will live
  names:
    kind: Book                        # Go-style Kind name (singular, capitalized)
    plural: books                     # Plural name used in kubectl (kubectl get books)
    singular: book                    # Singular name (kubectl get book <name>)
    shortNames:
    - bk                              # Optional shorthand (kubectl get bk)

  scope: Namespaced                   # Can be Namespaced or Cluster
                                      # "Namespaced" means each namespace can have its own Books

  versions:
    - name: v1alpha1                  # Version of our CRD API
      served: true                    # API server serves this version
      storage: true                   # This version is used for storing objects in etcd

      schema:                         # Validation schema (OpenAPI v3)
        openAPIV3Schema:
          type: object
          properties:
            spec:                     # Every CR has a "spec" section (desired state)
              type: object
              properties:
                title:                # Field: spec.title
                  type: string
                author:               # Field: spec.author
                  type: string
                publishedYear:        # Field: spec.publishedYear
                  type: integer

```

Apply it:
```bash
kubectl apply -f book-crd.yaml
```
```makefile
customresourcedefinition.apiextensions.k8s.io/books.fj.io created
```
Check it’s created:
```bash
kubectl get crd
kubectl describe crd books.fj.io
```

### Step 2 – Create a Custom Resource (CR)

Now that Kubernetes knows about Book, we can create instances of it.

**`book-sample.yaml`**
```yaml
apiVersion: fj.io/v1alpha1
kind: Book
metadata:
  name: go-programming
spec:
  title: "The Go Programming Language"
  author: "Alan Donovan"
  publishedYear: 2015
```

Apply it:
```bash
kubectl apply -f book-sample.yaml
```

Check:
```bash
kubectl get books
kubectl get book go-programming -o yaml
```

### Step 3 – Create multiple books

Let’s add more:

`book-sample-2.yaml`
```yaml
apiVersion: fj.io/v1alpha1
kind: Book
metadata:
  name: kubernetes-in-action
spec:
  title: "Kubernetes in Action"
  author: "Marko Luksa"
  publishedYear: 2018
```

Apply:
```bash
kubectl apply -f book-sample-2.yaml
```

List them:
```bash
kubectl get books
```

### Step 4 – Explore the schema

Use kubectl explain to see what fields exist:
```bash
kubectl explain book
kubectl explain book.spec
kubectl explain book.spec.title
```

### Step 5 – Clean up (optional)

If you want to remove everything:
```bash
kubectl delete -f book-sample.yaml
kubectl delete -f book-sample-2.yaml
kubectl delete crd books.fj.io
```

## 💻 Project

1. Deploy a Book CRD with fields: title, author, publishedYear.
2. Create at least two book instances:
    - "The Go Programming Language"
    - "Kubernetes in Action"
3. Use kubectl explain to inspect our CRD schema.
4. List all books with:

    ```bash
    kubectl get books
    ```

## ⭐ Stretch goal:

- Add a status field (available: true/false) and update it manually.
- Later, we’ll learn how to manage status automatically with a controller.