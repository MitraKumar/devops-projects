# Diagnose a migration Job stuck in ImagePullBackOff

When the app stays at `Init:1/2`, inspect the migration Pod’s events. Compare the registry in the failed pull with the image references rendered by Kustomize. Run these commands from `request-counter` after checking the [cluster context](gke-context.md).

```sh
kubectl describe pods -n request-counter-dev -l job-name=postgres-migrate
kubectl kustomize infra/k8s | grep 'image:'
```

A pull from `docker.io/library` means the short name resolved to Docker Hub. Use `ghcr.io/mitrakumar/request-counter-migrations:<published-sha>` and the matching server tag. Publishing an image leaves the manifests unchanged. A Job’s image is immutable, so verify the migration never started before recreating a blocked Job. A successful migration Pod shows `Completed`.

[Migration Job](../../request-counter/infra/k8s/migration.yml) · [Application Deployment](../../request-counter/infra/k8s/application.yml)
