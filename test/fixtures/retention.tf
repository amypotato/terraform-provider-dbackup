data "dbackup_retention_policy" "all" {
  name = "Keep All"
}
data "dbackup_encryption_profile" "vault" {
  name = "Lab vault"
}
resource "dbackup_job" "archive" {
  name                  = "Retention test"
  schedule              = "0 1 * * *"
  enabled               = false
  encryption_profile_id = data.dbackup_encryption_profile.vault.id
  source_id             = "lab-source"
  databases             = ["marker.sqlite"]
  destinations = [{
    adapter_id          = "lab-target"
    retention_policy_id = data.dbackup_retention_policy.all.id
  }]
}
