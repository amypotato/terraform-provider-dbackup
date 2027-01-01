variable "database_password" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "dbackup_credential" "example" {
  name            = "Orders login"
  type            = "USERNAME_PASSWORD"
  data_wo         = { username = "backup", password = var.database_password }
  data_wo_version = 1
}
