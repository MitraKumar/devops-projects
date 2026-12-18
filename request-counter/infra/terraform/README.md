# Request Counter GKE lab

Use Terraform 1.7+, gcloud, kubectl and gke-gcloud-auth-plugin. Choose a billing-enabled practice project where you can manage APIs, storage, networking, service accounts, IAM and GKE. Check for existing clusters before creating a new one.

```bash
cd request-counter/infra/terraform
export TF_VAR_project_id="YOUR_PROJECT_ID"
export GOOGLE_CLOUD_QUOTA_PROJECT="$TF_VAR_project_id"
export STATE_BUCKET="${TF_VAR_project_id}-request-counter-tfstate"
gcloud auth login
gcloud auth application-default login
# Terraform needs Resource Manager to refresh project services before planning.
gcloud services enable cloudresourcemanager.googleapis.com --project="$TF_VAR_project_id"
gcloud container clusters list --project="$TF_VAR_project_id"
```

## Create the state bucket once

The [GCS backend](https://developer.hashicorp.com/terraform/language/backend/gcs) needs an existing bucket. Create it separately so destroying the lab preserves the state history. Bucket names are globally unique. If creation fails, stop and resolve the error before continuing. Only use a bucket you control.

```bash
gcloud storage buckets create "gs://$STATE_BUCKET" \
  --project="$TF_VAR_project_id" --location=asia-south1 \
  --uniform-bucket-level-access --public-access-prevention &&
gcloud storage buckets update "gs://$STATE_BUCKET" --versioning
```

## Initialize and deploy

Restore all three environment variables in new shells. Terraform locks remote state automatically. The default workspace stores state at `gs://$STATE_BUCKET/request-counter/dev/gke/default.tfstate`. Keep bucket access restricted. Terraform caches backend settings under `.terraform/` and may write recovery state locally if a remote save fails.

```bash
terraform init -backend-config="bucket=$STATE_BUCKET"
terraform test
terraform plan
```

Review the interactive plan before approving billable resources in asia-south1. Run the command printed by the connect output to switch kubectl to GKE. Application resources and Argo CD are managed separately.

```bash
terraform apply
terraform output -raw connect
```

## Cleanup

Remove Kubernetes LoadBalancer Services and unwanted persistent volume claims before teardown. Back up data first. Cluster deletion protection is disabled. Project APIs stay enabled and stored object versions can continue to incur charges.

```bash
terraform destroy
kubectl config use-context docker-desktop
```

For final cleanup, stop concurrent Terraform runs and run the following from the Terraform directory after destroy. This removes all versions of the default state object and disables the Cloud Resource Manager API project-wide. The bucket remains. Skip this step if another tool needs that API or you want to keep state history.

```bash
make -C ../.. terraform-cleanup
```

Run `make -C ../.. terraform-bootstrap` before using Terraform again.
