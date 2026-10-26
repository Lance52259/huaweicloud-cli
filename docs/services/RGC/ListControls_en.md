# ListControls

This API is used to list all preset governance policies of RGC.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/controls`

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
hcloud RGC ListControls --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "controls": [
    {
      "behavior": "string",
      "control_objective": "string",
      "description": "Governance policy ID.",
      "framework": [
        "string"
      ],
      "guidance": "string",
      "identifier": "string",
      "implementation": "string",
      "name": "string",
      "owner": "string",
      "release_date": "2023-11-21T06:54:43.941Z",
      "resource": [
        "string"
      ],
      "service": "string",
      "severity": "string",
      "version": "string"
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
