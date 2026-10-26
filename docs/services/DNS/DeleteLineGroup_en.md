# DeleteLineGroup

This API is used to delete a line group. This API is not available in some regions. To use this API, submit a service ticket.

- Service: DNS (DNS)
- API Version: v2
- Request: `DELETE /v2.1/linegroups/{{linegroup_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --linegroup_id
    required    string    path    Line group ID
```

## Examples

```bash
hcloud DNS DeleteLineGroup --cli-profile=profileName --linegroup_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  name
    string    Line group name.
  lines.[N]
    array<string>    List of lines contained in a line group (resolution line IDs are used here).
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
    string    Line group description.
  line_id
    string    Line group ID
  created_at
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  updated_at
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "created_at": "2019-07-29T08:41:38.096",
  "description": "456",
  "line_id": "lgroup_ff8080826c33046a016c3ce46a3322cf",
  "lines": [
    "LA",
    "ST"
  ],
  "name": "linegroup",
  "status": "PENDING_DELETE",
  "updated_at": "2019-07-29T09:23:16.610"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
