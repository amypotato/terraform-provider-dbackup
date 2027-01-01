resource "dbackup_notification_channel" "example" {
  name    = "Email alerts"
  adapter = "email"
  config = {
    host   = "smtp.example.org"
    port   = "587"
    secure = "starttls"
    from   = "backup@example.org"
  }
  config_lists = { to = ["ops@example.org", "alerts@example.org"] }
}
