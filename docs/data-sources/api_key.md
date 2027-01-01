# dbackup_api_key (Data Source)

Find one API key visible in this tenant. The lookup requires `api-keys:read`. This returns key metadata only. Supply the actual bearer secret separately when configuring the provider.

## Example usage

```hcl
data "dbackup_api_key" "example" {
  name = "Reporting"
}

output "api_key_id" {
  value = data.dbackup_api_key.example.id
}
```

## Schema

Supply exactly one of `name` or `id`. Names are case-sensitive. If several objects match, use an ID. The result contains both attributes.

| Argument | Type | Behavior | Description |
|---|---|---|---|
| `id` | `string` | optional, computed | Object ID. |
| `name` | `string` | optional, computed | Exact, case-sensitive name. |
