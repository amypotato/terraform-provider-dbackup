variable "storage_secret" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "dbackup_destination" "example" {
  name    = "Archive bucket"
  adapter = "s3-generic"
  config = {
    bucket         = "orders-archive"
    region         = "us-east-1"
    endpoint       = "https://storage.example.org"
    forcePathStyle = true
  }
  secrets_wo = {
    accessKeyId     = "ACCESS_KEY_ID"
    secretAccessKey = var.storage_secret
  }
  secrets_wo_version = 1
}
