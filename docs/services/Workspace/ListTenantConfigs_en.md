# ListTenantConfigs

Queries custom tenant configurations.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/tenant-configs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    optional    string    query    Switch name.
```

## Examples

```bash
hcloud Workspace ListTenantConfigs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  function_configs.[N].id
    string    Function configuration ID.
  function_configs.[N].name
    string    Function configuration name.
  function_configs.[N].status
    string    Status of the function configuration switch. Options: - **ON**: enabled; **OFF**: disabled
  function_configs.[N].values.[N].key
    string    Key of a configuration item.
  function_configs.[N].values.[N].value
    string    Value of a configuration item.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "function_configs": [
    {
      "id": "xx"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
