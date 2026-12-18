# Choose the quota project for Terraform

The Google Cloud CLI uses your `gcloud auth login` session. Terraform can use Application Default Credentials (ADC), which have a separate login and quota project. If the CLI can list your bucket but Terraform reports HTTP 400 with “User project specified in the request is invalid”, check which project ADC uses for quota.

```bash
gcloud auth application-default login
export TF_VAR_project_id="YOUR_PROJECT_ID"
export GOOGLE_CLOUD_QUOTA_PROJECT="$TF_VAR_project_id"
export STATE_BUCKET="${TF_VAR_project_id}-request-counter-tfstate"
```

The quota override lasts for this shell. The Makefile reads these exports, so restore them in each new terminal. Use the actual bucket name if you chose a different one.

[Lab setup](../../request-counter/infra/terraform/README.md)
