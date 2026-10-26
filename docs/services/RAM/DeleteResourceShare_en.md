# DeleteResourceShare

This API is used to delete a specified resource share. This operation does not delete the resources but stops sharing the resources with other accounts.

- Service: RAM (RAM)
- API Version: v1
- Request: `DELETE /v1/resource-shares/{{resource_share_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --resource_share_id
    required    string    path    ID of the resource share.
```

## Examples

```bash
hcloud RAM DeleteResourceShare --cli-profile=profileName --resource_share_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
