# Check which cluster kubectl targets

Docker Desktop and GKE can both have a namespace called `request-counter-dev`. After applying the lab, run these commands from `request-counter` to select GKE and confirm the active context before changing workloads.

```sh
gcloud container clusters get-credentials request-counter-dev \
  --region=asia-south1 --project="$TF_VAR_project_id"
kubectl config current-context
kubectl get pods -n request-counter-dev
```

Use `kubectl config use-context docker-desktop` to switch back. If you customized the region, use the connection command printed by `terraform -chdir=infra/terraform output -raw connect`.

[Connection output](../../request-counter/infra/terraform/main.tf)
