# Wait for the schema before serving requests

The application’s second init container waits for the migration Job to succeed. If the wait times out, Kubernetes retries the init container and the server stays stopped. A completed Job from an older release can satisfy this check, so recreate the Job before rolling out a new migration.

```sh
kubectl wait -n request-counter-dev --for=condition=complete job/postgres-migrate --timeout=300s
```

[Project example](../../request-counter/infra/k8s/wait-for-migration.yaml)
