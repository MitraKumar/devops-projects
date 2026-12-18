# Apply one Kustomize patch to two workloads

Both workloads use the same PostgreSQL check. Kustomize targets each by kind and name. Patch order matters here because the application’s next patch appends to the init container list created by this one.

```yaml
patches:
  - path: wait-for-postgres.yaml
    target:
      kind: Deployment
      name: requests-counter
  - path: wait-for-postgres.yaml
    target:
      kind: Job
      name: postgres-migrate
```

[Project example](../../request-counter/infra/k8s/kustomization.yaml)
