resource "dbackup_database_assignment_rule" "example" {
  source_id = "SOURCE_ID"
  tenant_id = "TENANT_ID"
  pattern   = "orders_*"
  priority  = 10
}
