.PHONY: build build-migrate run migrate images

build:
	@go build -o ./out/server ./cmd/server

build-migrate:
	@go build -o ./out/migrate ./cmd/migrate

run: build
	@./out/server

migrate: build-migrate
	@./out/migrate

images:
	docker build --target migrations -t request-counter-migrations:1.0 .
	docker build --target server -t request-counter:1.0 .

.PHONY: provision-gcs-backend terraform-bootstrap terraform-init terraform-plan terraform-apply terraform-destroy
provision-gcs-backend:
	gcloud storage buckets create "gs://$(STATE_BUCKET)" \
		--project="$(TF_VAR_project_id)" \
		--location=asia-south1 \
		--uniform-bucket-level-access \
		--public-access-prevention
	gcloud storage buckets update "gs://$(STATE_BUCKET)" --versioning

terraform-bootstrap:
	gcloud services enable cloudresourcemanager.googleapis.com --project="$(TF_VAR_project_id)"

terraform-init:
	terraform -chdir=infra/terraform init -input=false -backend-config="bucket=$(STATE_BUCKET)"

terraform-plan:
	terraform -chdir=infra/terraform plan

terraform-apply:
	terraform -chdir=infra/terraform apply

terraform-destroy:
	terraform -chdir=infra/terraform destroy

# Final teardown only. Run terraform-destroy first and stop concurrent applies.
.PHONY: terraform-cleanup
terraform-cleanup: terraform-init
	@workspaces=$$(terraform -chdir=infra/terraform workspace list -no-color) || exit 1; \
	if [ "$$workspaces" != "* default" ]; then \
		echo "Cleanup requires only the default workspace." >&2; exit 1; \
	fi
	@resources=$$(terraform -chdir=infra/terraform state list) || exit 1; \
	if [ -n "$$resources" ]; then \
		echo "State still tracks resources. Run make terraform-destroy first." >&2; exit 1; \
	fi
	gcloud storage rm --all-versions "gs://$(STATE_BUCKET)/request-counter/dev/gke/default.tfstate"
	gcloud services disable cloudresourcemanager.googleapis.com --project="$(TF_VAR_project_id)"
