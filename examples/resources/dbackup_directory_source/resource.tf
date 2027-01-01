resource "dbackup_directory_source" "example" {
  name          = "Daily exports"
  adapter       = "sftp"
  credential_id = "CREDENTIAL_ID"
  config        = { host = "files.example.org", port = 22 }
}
