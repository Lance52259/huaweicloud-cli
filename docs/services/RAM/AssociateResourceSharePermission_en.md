# AssociateResourceSharePermission

This API is used to associate or replace the RAM managed permission for a resource type included in a resource share. You can have only one permission associated with each resource type in the resource share. You can associate a new RAM managed permission with a resource type only when there are currently no resources of that resource type in the resource share.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-shares/{{resource_share_id}}/associate-permission`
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
  --permission_id
    required    string    body    ID of the RAM managed permission.
  --replace
    optional    boolean    body    Whether to use the specified permission to replace the existing permission associated with the resource share or to associate the specified permission for the current resource type with the resource share. Set this parameter to true to replace the current permission with the specified permission for the same resource type. Set this parameter to false to associate the specified permission with the current resource type. The default value is false. Only one permission can be associated with each resource type in the resource share. If the resource share already has a permission for the specified resource type and this parameter is set to false, an error is returned. This helps prevent accidental overwriting of the permission.
```

## Examples

1. Run `hcloud RAM AssociateResourceSharePermission --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM AssociateResourceSharePermission --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "permission_id": "value",
    "replace": true
  },
  "path": {
    "resource_share_id": "value"
  }
}
```

```bash
hcloud RAM AssociateResourceSharePermission --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
