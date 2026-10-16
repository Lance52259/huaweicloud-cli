# ListResourceSharePermissions

This API is used to get the details of RAM managed permissions associated with a resource share.

- Service: RAM (RAM)
- API Version: v1
- Request: `GET /v1/resource-shares/{{resource_share_id}}/associated-permissions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --resource_share_id
    required    string    path    ID of the resource share.
  --limit
    optional    integer    query    Maximum number of entries that can be displayed on a page.
  --marker
    optional    string    query    Page marker.
  --permission_name
    optional    string    query    Name of the RAM managed permission.
```

## Examples

1. Run `hcloud RAM ListResourceSharePermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM ListResourceSharePermissions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "resource_share_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "permission_name": "value"
  }
}
```

```bash
hcloud RAM ListResourceSharePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "associated_permissions": [
    {
      "created_at": "2022-09-19T02:12:30.736Z",
      "permission_id": "string",
      "permission_name": "string",
      "resource_type": "string",
      "status": "string",
      "updated_at": "2022-09-19T02:12:30.736Z"
    }
  ],
  "page_info": {
    "current_count": 2000,
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
