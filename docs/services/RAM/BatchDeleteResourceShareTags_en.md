# BatchDeleteResourceShareTags

This API is used to delete the specified tags from resource shares.

- Service: RAM (RAM)
- API Version: v1
- Request: `POST /v1/resource-shares/{{resource_share_id}}/tags/delete`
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
  --tags.[N].key
    required    string    body    Identifier or name of the tag key.
  --tags.[N].value
    optional    string    body    Tag value. You can set the tag value to an empty string but not null.
```

## Examples

1. Run `hcloud RAM BatchDeleteResourceShareTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM BatchDeleteResourceShareTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "resource_share_id": "value"
  }
}
```

```bash
hcloud RAM BatchDeleteResourceShareTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
