resource "dbackup_database_assignment" "example" {
  source_id = "SOURCE_ID"
  database  = "orders.eu"
  tenant_id = "CUSTOMER_ID"
}
