resource "dbackup_source" "example" {
  name          = "Orders database"
  adapter       = "mysql"
  credential_id = "CREDENTIAL_ID"
  config        = { host = "mysql.example.org", port = 3306 }
}
