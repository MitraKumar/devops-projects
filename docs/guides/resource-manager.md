# Enable Resource Manager before the first plan

Terraform refreshes existing project services before planning changes. A 403 with `SERVICE_DISABLED` can point to the Compute, IAM and GKE resources at once. Check the service named in the error details. If it is `cloudresourcemanager.googleapis.com`, enable it separately so the refresh can finish.

```sh
# From request-counter with the project variables exported
make terraform-bootstrap
make terraform-plan
```

After a partial apply, review any replacements in the new plan before proceeding. A failed operation can leave resources marked for replacement even when the API is already enabled.

[Bootstrap target](../../request-counter/Makefile)
