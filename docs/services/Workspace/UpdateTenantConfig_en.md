# UpdateTenantConfig

Modifies a custom tenant configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/tenant-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --function_config.id
    optional    string    body    Function configuration ID.
  --function_config.name
    optional    string    body    Function configuration name.
  --function_config.status
    optional    string    body    Status of the function configuration switch. Options: - **ON**: enabled; **OFF**: disabled
  --function_config.values.[N].key
    optional    string    body    Key of a configuration item.
  --function_config.values.[N].value
    optional    string    body    Value of a configuration item.
```

## Examples

1. Run `hcloud Workspace UpdateTenantConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateTenantConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "function_config": {
      "id": "value",
      "name": "value",
      "status": "value",
      "values": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateTenantConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
