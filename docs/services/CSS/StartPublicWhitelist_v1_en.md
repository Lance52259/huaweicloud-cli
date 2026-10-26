# StartPublicWhitelist

This API is used to enable the public network access control whitelist.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/public/whitelist/update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose public network access control whitelist you want to enable.
  --white_list
    required    string    body    IP address of the user for whom the whitelist is enabled.
```

## Examples

```bash
hcloud CSS StartPublicWhitelist/v1 --cli-profile=profileName --project_id=value --cluster_id=value --white_list=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
