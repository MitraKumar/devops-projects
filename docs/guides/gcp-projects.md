# Check and switch Google Cloud projects

Run `gcloud config get-value project` to see the default project for the active CLI configuration. List the projects your account can access and replace `YOUR_PROJECT_ID` with a value from the `PROJECT_ID` column.

```sh
gcloud config get-value project
gcloud projects list
gcloud config set project YOUR_PROJECT_ID
gcloud config get-value project
```

For a single command, use `gcloud container clusters list --project=OTHER_PROJECT_ID` to leave the default unchanged. Switching the CLI project leaves your [Terraform environment variables](gcp-credentials.md) and [kubectl context](kubectl-contexts.md) unchanged. Check each before deploying.

[Request Counter setup](../../request-counter/infra/terraform/README.md)
