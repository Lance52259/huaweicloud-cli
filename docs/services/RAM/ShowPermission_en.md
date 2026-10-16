# ShowPermission

This API is used to get the details of RAM managed permissions of the specified version for the specified resource type. If the permission version is not specified, the information about the default permission version is returned.

- Service: RAM (RAM)
- API Version: v1
- Request: `GET /v1/permissions/{{permission_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --permission_id
    required    string    path    ID of the RAM managed permission.
  --permission_version
    optional    integer    query    Version of the permission.
```

## Examples

```bash
hcloud RAM ShowPermission --cli-profile=profileName --permission_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permission": {
    "content": "string",
    "created_at": "2022-08-22T11:40:31.871Z",
    "default_version": false,
    "id": "string",
    "is_resource_type_default": true,
    "name": "string",
    "permission_type": "string",
    "permission_urn": "string",
    "resource_type": "string",
    "status": "string",
    "updated_at": "2022-08-22T11:40:31.871Z",
    "version": 1
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
