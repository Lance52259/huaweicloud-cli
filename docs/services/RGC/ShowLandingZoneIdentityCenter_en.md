# ShowLandingZoneIdentityCenter

This API is used to query the information about IAM Identity Center users.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/landing-zone/identity-center`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RGC ShowLandingZoneIdentityCenter --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  identity_store_id
    string    ID of the IAM Identity Center directory.
  user_portal_url
    string    Login URL of the IAM Identity Center.
  permission_sets.[N].permission_set_id
    string    ID of a permission set.
  permission_sets.[N].permission_set_name
    string    Name of a permission set.
  permission_sets.[N].description
    string    Description of a permission set.
  groups.[N].group_id
    string    ID of a user group in IAM Identity Center.
  groups.[N].group_name
    string    Name of a user group.
  groups.[N].description
    string    Information about a user group in IAM Identity Center.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "description": "string",
      "group_id": "string",
      "group_name": "string"
    }
  ],
  "identity_store_id": "string",
  "permission_sets": [
    {
      "description": "string",
      "permission_set_id": "string",
      "permission_set_name": "string"
    }
  ],
  "user_portal_url": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
