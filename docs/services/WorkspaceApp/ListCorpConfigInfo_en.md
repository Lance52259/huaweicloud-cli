# ListCorpConfigInfo

Configuration loading sequence: Queries enterprise-level configurations. If no configurations are found, the default Apollo configuration will be used. If no Apollo configurations are found, there will be no response.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/bundles/batch-query-config-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --items.[N]
    required    array<string>    body    Queries keys requested by company configurations.
```

## Examples

1. Run `hcloud WorkspaceApp ListCorpConfigInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListCorpConfigInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "items": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp ListCorpConfigInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  config_infos.[N].config_key
    string    configKey to be queried.
  config_infos.[N].config_value
    string    Queried **configValue** corresponded to **configKey**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config_infos": [
    {
      "config_key": "165454xx5845",
      "config_value": "165454xx5845"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
