terraform {
  required_version = ">= 1.11.0"
  required_providers {
    dbackup = {
      source  = "local/dbackup"
      version = "0.1.0"
    }
  }
}

provider "dbackup" {}

variable "secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

variable "revision" {
  type    = number
  default = 1
}

resource "dbackup_credential" "login" {
  name            = "Test login"
  type            = "USERNAME_PASSWORD"
  data_wo         = { username = "lab", password = var.secret }
  data_wo_version = var.revision
}
resource "dbackup_source" "db" {
  name          = "Test MySQL"
  adapter       = "mysql"
  config        = { host = "mysql.invalid", port = 3306 }
  credential_id = dbackup_credential.login.id
}
resource "dbackup_destination" "storage" {
  name    = "Test storage"
  adapter = "s3-generic"
  config = {
    bucket         = "lab"
    region         = "us-east-1"
    endpoint       = "https://storage.invalid"
    forcePathStyle = true
  }
  secrets_wo         = { accessKeyId = "lab", secretAccessKey = var.secret }
  secrets_wo_version = var.revision
}
resource "dbackup_directory_source" "files" {
  name               = "Test SFTP"
  adapter            = "sftp"
  config             = { host = "sftp.invalid", username = "lab" }
  secrets_wo         = { password = var.secret }
  secrets_wo_version = var.revision
}
resource "dbackup_notification_channel" "notify" {
  name               = "Test webhook"
  adapter            = "generic-webhook"
  secrets_wo         = { webhookUrl = "https://notify.invalid/${var.secret}" }
  secrets_wo_version = var.revision
}
data "dbackup_retention_policy" "keep" {
  name = "Keep All"
}
data "dbackup_naming_template" "standard" {
  name = "Standard"
}
data "dbackup_encryption_profile" "existing" {
  name = "Lab vault"
}
resource "dbackup_job" "backup" {
  encryption_profile_id = data.dbackup_encryption_profile.existing.id
  name                  = "Acceptance backup"
  schedule              = var.revision == 1 ? "0 2 * * *" : "15 3 * * *"
  enabled               = false
  source_id             = dbackup_source.db.id
  backup_mode           = "INCREMENTAL"
  full_every_days       = var.revision == 1 ? 14 : 10
  verify_by_hash        = true
  databases             = ["orders", "inventory"]
  folders = [{
    adapter_id       = dbackup_directory_source.files.id
    path             = "exports"
    exclude_patterns = ["*.tmp"]
  }]
  destinations = [{
    adapter_id          = dbackup_destination.storage.id
    retention_policy_id = data.dbackup_retention_policy.keep.id
  }]
  naming_template_id  = data.dbackup_naming_template.standard.id
  notification_ids    = [dbackup_notification_channel.notify.id]
  notification_events = "FAILED"
}

resource "dbackup_tenant" "customer" {
  name = "Customer ${var.revision}"
}
resource "dbackup_connection_share" "notice" {
  adapter_id    = dbackup_notification_channel.notify.id
  tenant_ids    = [dbackup_tenant.customer.id]
  allow_unshare = true
}
resource "dbackup_database_assignment_rule" "orders" {
  source_id = dbackup_source.db.id
  tenant_id = dbackup_tenant.customer.id
  pattern   = "orders_*"
}
data "dbackup_user" "member" {
  name = "New member"
}
data "dbackup_group" "group" {
  name = var.revision == 1 ? "Lab reader" : "Lab jobs"
}
resource "dbackup_tenant_member" "member" {
  tenant_id = "default"
  user_id   = data.dbackup_user.member.id
  group_id  = data.dbackup_group.group.id
}
