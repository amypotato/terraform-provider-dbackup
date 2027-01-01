variable "webhook_url" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "dbackup_notification_channel" "example" {
  name               = "Backup failures"
  adapter            = "generic-webhook"
  secrets_wo         = { webhookUrl = var.webhook_url }
  secrets_wo_version = 1
}
