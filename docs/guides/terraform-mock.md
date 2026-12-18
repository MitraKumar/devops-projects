# Test a Terraform plan without creating a cluster

A mock Google provider supplies simulated resource values. The lab test uses `command = plan` to check the Autopilot settings, region and API cleanup policy. From the repository root, initialize the provider without connecting to the state bucket.

```sh
cd request-counter/infra/terraform
terraform init -backend=false
terraform test
```

A passing test confirms the assertions in the test file. Use a live plan after [backend initialization](gcs-backend.md) to check the actual project and remote state.

[Mock plan assertions](../../request-counter/infra/terraform/practice.tftest.hcl)
