# Store Terraform state in Cloud Storage

Terraform needs the bucket during initialization, before it can create resources in the plan. From `request-counter`, export the [project variables](gcp-credentials.md) and create the versioned bucket once. Skip the first command when reusing your bucket.

```sh
make provision-gcs-backend
make terraform-init
```

The backend combines the bucket name, configured prefix and workspace name. For the default workspace, the object is `gs://$STATE_BUCKET/request-counter/dev/gke/default.tfstate`. State locking prevents concurrent Terraform writes. Object versioning preserves earlier copies for recovery.

[Backend configuration](../../request-counter/infra/terraform/versions.tf)
