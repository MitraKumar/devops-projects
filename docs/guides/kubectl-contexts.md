# Manage multiple clusters with kubectl

A context in your kubeconfig ties a cluster to credentials and an optional default namespace. Run `kubectl config get-contexts` to list them. The asterisk marks the current context. If your GKE cluster is missing, [fetch its credentials](gke-context.md) first.

```sh
kubectl config get-contexts
kubectl config current-context

# Check Docker Desktop once without switching contexts.
kubectl --context=docker-desktop get pods -n request-counter-dev

# Replace GKE_CONTEXT with a name from the NAME column.
kubectl config use-context GKE_CONTEXT
kubectl config current-context
kubectl get pods -n request-counter-dev
kubectl config use-context docker-desktop
```

The `--context` flag selects a cluster for one command. `use-context` changes the default for subsequent commands, including those in other terminals sharing the same kubeconfig. In scripts, specify both `--context` and `--namespace` so a manual switch cannot redirect a deployment.
