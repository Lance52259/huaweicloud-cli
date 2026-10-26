# DeleteCustomLine

This API is used to delete a custom line.

- Service: DNS (DNS)
- API Version: v2
- Request: `DELETE /v2.1/customlines/{{line_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --line_id
    required    string    path    Custom line ID
```

## Examples

```bash
hcloud DNS DeleteCustomLine --cli-profile=profileName --line_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  line_id
    string    Resolution line ID.
  name
    string    Custom line name.
  ip_segments.[N]
    array<string>    IP address range.
  created_at
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  updated_at
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_UPDATE: Updating
    - PENDING_DELETE: Deleting
    - PENDING_FREEZE: Freezing
    - FREEZE: Frozen
    - ERROR: Failed
  description
    string    Custom line description.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "created_at": "2019-04-10T12:03:17.827",
  "description": "123",
  "ip_segments": [
    "1.1.1.1-1.1.1.1",
    "1.1.1.2-1.1.1.3"
  ],
  "line_id": "custom_2ce45ef669fc87870169fcbada7a0007",
  "name": "customline",
  "status": "PENDING_DELETE",
  "updated_at": "2019-04-10T12:03:17.827"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
