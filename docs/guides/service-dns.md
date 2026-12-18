# Reach PostgreSQL by Service name

The application and migration Job use `postgres` as their database hostname. Kubernetes resolves this short Service name in the Pod’s namespace, so replacing the database Pod does not require editing either client.

```yaml
- name: POSTGRES_HOST
  value: "postgres"
- name: POSTGRES_PORT
  value: "5432"
```

[Project example](../../request-counter/infra/k8s/migration.yml)
