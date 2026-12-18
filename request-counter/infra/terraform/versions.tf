terraform {
  required_version = ">= 1.7.0"
  backend "gcs" {
    prefix = "request-counter/dev/gke"
  }

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 7.0"
    }
  }
}
