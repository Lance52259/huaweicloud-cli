# UpdateResourceShare

This API is used to modify the properties of a resource share.

- Service: RAM (RAM)
- API Version: v1
- Request: `PUT /v1/resource-shares/{{resource_share_id}}`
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
  --name
    required    string    body    Name of the resource share.
  --allow_external_principals
    optional    boolean    body    Whether resources can be shared with any accounts outside the organization.
  --description
    optional    string    body    Description of the resource share.
```

## Examples

1. Run `hcloud RAM UpdateResourceShare --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM UpdateResourceShare --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "allow_external_principals": true,
    "description": "value",
    "name": "value"
  },
  "path": {
    "resource_share_id": "value"
  }
}
```

```bash
hcloud RAM UpdateResourceShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_share": {
    "allow_external_principals": true,
    "created_at": "2023-01-30T11:29:17.578Z",
    "description": "string",
    "id": "string",
    "name": "string",
    "owning_account_id": "string",
    "status": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "updated_at": "2023-01-30T11:29:17.578Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
