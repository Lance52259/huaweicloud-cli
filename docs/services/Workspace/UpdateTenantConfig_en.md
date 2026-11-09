# UpdateTenantConfig

Modifies a custom tenant configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/tenant-configs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace UpdateTenantConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace UpdateTenantConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "function_config": {
      "id": "string",
      "name": "string",
      "status": "ON",
      "values": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace UpdateTenantConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
