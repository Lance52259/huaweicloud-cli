# DeleteDirectConnect

This API is used to delete pay-per-use connections only. You can only unsubscribe them yearly/monthly connections.

- Service: DC (DC)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/dcaas/direct-connects/{{direct_connect_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --direct_connect_id
    required    string    path    Specifies the connection ID.
```

## Examples

```bash
hcloud DC DeleteDirectConnect --cli-profile=profileName --project_id=value --direct_connect_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
