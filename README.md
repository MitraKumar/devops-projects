# DevOps capstone projects

I use this repository to learn DevOps by building small services and working through the decisions involved in running them. Each project has its own setup instructions. The [learning guides](docs/guides/) explain individual techniques with short examples from the code.

## Projects

- [Request Counter](request-counter/README.md)

## Learning guides

| Topic | Guides |
| --- | --- |
| Docker | [Compose readiness](docs/guides/compose-readiness.md) · [Build cache](docs/guides/docker-cache.md) · [Multiple image targets](docs/guides/docker-targets.md) |
| Go and PostgreSQL | [Embedded SQL](docs/guides/embedded-sql.md) · [Goose migration versions](docs/guides/goose-versions.md) · [Temporary tables in tests](docs/guides/temporary-tables.md) |
| Kubernetes infrastructure | [Manage multiple clusters](docs/guides/kubectl-contexts.md) · [Service discovery](docs/guides/service-dns.md) · [Persistent storage](docs/guides/postgres-storage.md) · [Kustomize patches](docs/guides/kustomize-patches.md) |
| Startup order | [Wait for PostgreSQL](docs/guides/postgres-init.md) · [Wait for migrations](docs/guides/migration-completion.md) |
| Kubernetes permissions | [Job access with RBAC](docs/guides/migration-rbac.md) · [ServiceAccount tokens](docs/guides/service-account-token.md) |
| GitHub Actions | [Build matrix](docs/guides/build-matrix.md) · [GHCR authentication](docs/guides/ghcr-login.md) · [Commit SHA tags](docs/guides/image-tags.md) |
| Google Cloud | [Switch projects](docs/guides/gcp-projects.md) · [Terraform credentials](docs/guides/gcp-credentials.md) · [Resource Manager API](docs/guides/resource-manager.md) |
| Terraform | [GCS backend](docs/guides/gcs-backend.md) · [Mock plans](docs/guides/terraform-mock.md) · [State cleanup](docs/guides/state-cleanup.md) |
| GKE | [Autopilot clusters](docs/guides/gke-autopilot.md) · [Connect to GKE](docs/guides/gke-context.md) · [Image pull failures](docs/guides/ghcr-pulls.md) |
