# ListEnabledControls

This API is used to list all enabled governance policies in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/enabled-controls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Maximum number of pages that can be displayed on at once.
  --marker
    optional    string    query    Page marker.
```

## Examples

```bash
hcloud RGC ListEnabledControls --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enabled_controls": [
    {
      "behavior": "string",
      "control_identifier": "string",
      "control_objective": "string",
      "description": "string",
      "manage_account_id": "string",
      "name": "string",
      "owner": "string",
      "regional_preference": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  }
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
