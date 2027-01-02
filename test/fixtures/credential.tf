data "dbackup_credential" "login" {
  name = dbackup_credential.login.name
  lifecycle {
    postcondition {
      condition = (
        self.id == dbackup_credential.login.id &&
        self.type == "USERNAME_PASSWORD" &&
        self.secret_status["password"] &&
        timecmp(self.updated_at, self.created_at) >= 0
      )
      error_message = "The saved login must report a password and valid timestamps."
    }
  }
}
