# Limit Job access with a namespaced Role

The RoleBinding grants the `migration-reader` ServiceAccount permission to observe one Job. The name restriction also applies to list and watch requests, which must select that Job by `metadata.name`. The Role grants no permission to change the Job.

```yaml
rules:
  - apiGroups: ["batch"]
    resources: ["jobs"]
    resourceNames: ["postgres-migrate"]
    verbs: ["get", "list", "watch"]
```

[Project example](../../request-counter/infra/k8s/migration-reader.yaml)
