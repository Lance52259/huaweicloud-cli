# UpdateHosts

Updates the Workspace host information by host ID. This API is provided for the console and Xsuperzone.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --hosts.[N].auto_placement
    optional    string    body    Auto placement. **off** indicates that auto placement is disabled, and **on** indicates that auto placement is enabled.
  --hosts.[N].host_id
    optional    string    body    Workspace host ID.
  --hosts.[N].name
    optional    string    body    Workspace host name.
```

## Examples

```bash
hcloud Workspace UpdateHosts --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
