# Provision a regional GKE Autopilot cluster

The lab selects Autopilot so GKE manages the worker nodes. Terraform supplies the region, network, subnet and node service account. The following excerpt shows how the cluster uses the dedicated network.

```hcl
location         = var.region
enable_autopilot = true
network          = google_compute_network.practice.id
subnetwork       = google_compute_subnetwork.nodes.id
```

The default region is `asia-south1` (Mumbai). Applying the Terraform plan provisions the cluster. Deploying the application is a separate step, and running Pods can incur charges even when the server receives no requests.

[Cluster configuration](../../request-counter/infra/terraform/main.tf)
