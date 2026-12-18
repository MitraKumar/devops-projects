mock_provider "google" {}

variables {
  project_id = "example-practice"
}

run "practice_cluster" {
  command = plan

  assert {
    condition = (
      google_container_cluster.practice.enable_autopilot &&
      google_container_cluster.practice.location == "asia-south1" &&
      !google_container_cluster.practice.deletion_protection
    )
    error_message = "Expected a disposable regional Autopilot cluster."
  }

  assert {
    condition     = alltrue([for api in google_project_service.api : !api.disable_on_destroy])
    error_message = "Destroying the lab must leave project APIs enabled."
  }
}
