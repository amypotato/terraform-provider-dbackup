data "dbackup_credential" "login" {
  name = dbackup_credential.login.name
  lifecycle {
    postcondition {
      condition = (
        self.id == dbackup_credential.login.id &&
        self.description == "Lab login profile" &&
        self.type == "USERNAME_PASSWORD" &&
        self.secret_status["password"] &&
        timecmp(self.updated_at, self.created_at) >= 0
      )
      error_message = "The saved login must report a password and valid timestamps."
    }
  }
}

data "dbackup_credentials" "inventory" {
  lifecycle {
    postcondition {
      condition = (
        self.credential_ids == toset([dbackup_credential.login.id]) &&
        self.credentials[dbackup_credential.login.id].name == dbackup_credential.login.name &&
        self.credentials[dbackup_credential.login.id].description == data.dbackup_credential.login.description &&
        self.credentials[dbackup_credential.login.id].secret_status["password"]
      )
      error_message = "The inventory must match the saved credential and its lookup."
    }
  }
}
