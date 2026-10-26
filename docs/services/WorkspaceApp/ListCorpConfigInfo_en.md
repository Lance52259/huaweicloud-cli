# ListCorpConfigInfo

Configuration loading sequence: Queries enterprise-level configurations. If no configurations are found, the default Apollo configuration will be used. If no Apollo configurations are found, there will be no response.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/bundles/batch-query-config-info`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --items.[N]
    required    array<string>    body    Queries keys requested by company configurations.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListCorpConfigInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListCorpConfigInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListCorpConfigInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
