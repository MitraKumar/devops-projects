# Decide when to retire Terraform state

For routine teardown, run `make terraform-destroy` from `request-counter` and review the proposed deletions. Keep the bucket and state history for the next practice session. Check the active backend before teardown and inspect what remains afterward.

```sh
terraform -chdir=infra/terraform workspace list
terraform -chdir=infra/terraform state list
```

Reserve `make terraform-cleanup` for final retirement. It requires an empty default workspace with no other workspaces, deletes all versions of that state object, and disables the Cloud Resource Manager API across the project. Stop concurrent runs first and skip cleanup if other tools depend on that API.

[Cleanup checks](../../request-counter/Makefile)
