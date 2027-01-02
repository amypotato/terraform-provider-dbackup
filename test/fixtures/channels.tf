data "dbackup_notification_channels" "inventory" {
  lifecycle {
    postcondition {
      condition = (
        self.channel_ids == toset(["lab-alerts", dbackup_notification_channel.notify.id]) &&
        self.channels["lab-alerts"].adapter == "email" &&
        self.channels[dbackup_notification_channel.notify.id].name == dbackup_notification_channel.notify.name &&
        !self.channels[dbackup_notification_channel.notify.id].provided
      )
      error_message = "The inventory must include both the seeded email and managed webhook."
    }
  }
}
