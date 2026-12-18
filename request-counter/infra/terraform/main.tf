variable "project_id" {
  type        = string
  description = "Existing Google Cloud practice project with billing enabled."
  nullable    = false
}

variable "region" {
  type    = string
  default = "asia-south1"
}

provider "google" {
  project = var.project_id
  region  = var.region
}

resource "google_project_service" "api" {
  for_each = toset([
    "compute.googleapis.com",
    "container.googleapis.com",
    "iam.googleapis.com",
  ])

  service            = each.key
  disable_on_destroy = false
}

resource "google_compute_network" "practice" {
  name                    = "request-counter"
  auto_create_subnetworks = false
  depends_on              = [google_project_service.api]
}

resource "google_compute_subnetwork" "nodes" {
  name          = "request-counter-nodes"
  network       = google_compute_network.practice.id
  ip_cidr_range = "10.10.0.0/20"
}

resource "google_service_account" "nodes" {
  account_id = "request-counter-nodes"
  depends_on = [google_project_service.api]
}

resource "google_project_iam_member" "nodes" {
  project = var.project_id
  role    = "roles/container.defaultNodeServiceAccount"
  member  = "serviceAccount:${google_service_account.nodes.email}"
}

resource "google_container_cluster" "practice" {
  name                = "request-counter-dev"
  location            = var.region
  enable_autopilot    = true
  deletion_protection = false
  network             = google_compute_network.practice.id
  subnetwork          = google_compute_subnetwork.nodes.id

  ip_allocation_policy {}

  cluster_autoscaling {
    auto_provisioning_defaults {
      service_account = google_service_account.nodes.email
      oauth_scopes    = ["https://www.googleapis.com/auth/cloud-platform"]
    }
  }

  depends_on = [google_project_iam_member.nodes]
}

output "connect" {
  value = "gcloud container clusters get-credentials ${google_container_cluster.practice.name} --region ${var.region} --project ${var.project_id}"
}
