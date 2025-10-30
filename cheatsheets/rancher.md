# Rancher Commands Cheatsheet

## Rancher Server (Docker install)
```bash
docker run -d --restart=unless-stopped   -p 80:80 -p 443:443   rancher/rancher:latest
```

## Rancher CLI (after installing `rancher` binary)
```bash
rancher login https://<rancher-server> --token <token>
rancher context ls                 # List contexts
rancher kubectl get pods -A        # Run kubectl via Rancher CLI
```

## Cluster Management
```bash
rancher clusters                   # List clusters
rancher clusters create <name>     # Create cluster (cloud-specific options)
rancher clusters delete <name>     # Delete cluster
```

## Projects & Namespaces
```bash
rancher projects                   # List projects
rancher projects create <name>
rancher namespaces ls
```

## Apps (via Helm/Charts)
```bash
rancher apps ls
rancher apps install <chart> <name>
rancher apps delete <name>
```

## Users & Access
```bash
rancher users ls
rancher users create --username user1 --password pass1
rancher roles ls
```
