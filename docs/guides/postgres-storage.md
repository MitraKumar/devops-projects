# Keep database files across Pod replacements

The StatefulSet mounts storage from a persistent volume claim at the PostgreSQL data directory. A replacement Pod can reuse the data while the claim and its backing volume remain intact. A backup is still needed to recover from accidental row deletion.

```yaml
volumes:
  - name: postgres-storage
    persistentVolumeClaim:
      claimName: postgres-pvc
```

[Project example](../../request-counter/infra/k8s/postgres.yml)
