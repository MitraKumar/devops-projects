# Mount API credentials only where needed

The ServiceAccount disables automatic token mounting. The Pod projects a token, cluster CA certificate and namespace into a volume. Only the migration check mounts it, so the HTTP server and PostgreSQL check receive no API token.

```yaml
volumeMounts:
  - name: migration-api
    mountPath: /var/run/secrets/kubernetes.io/serviceaccount
    readOnly: true
```

[Project example](../../request-counter/infra/k8s/wait-for-migration.yaml)
