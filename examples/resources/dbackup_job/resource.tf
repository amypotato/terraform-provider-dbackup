resource "dbackup_job" "example" {
  name      = "orders-archive"
  schedule  = "0 2 * * *"
  enabled   = false
  source_id = "SOURCE_ID"
  databases = ["orders"]

  destinations = [{
    adapter_id          = "DESTINATION_ID"
    retention_policy_id = "POLICY_ID"
  }]
}
