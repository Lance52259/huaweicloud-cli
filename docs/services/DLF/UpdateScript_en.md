# UpdateScript

Modifying a Script

- Service: DLF (DLF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/scripts/{{script_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --script_name
    required    string    path    -
  --configuration
    optional    string    body    Script parameters
  --connectionName
    optional    string    body    Name of the connection associated with the script
  --content
    optional    string    body    Script content
  --database
    optional    string    body    Database where the script is executed
  --directory
    optional    string    body    Directory associated with the script
  --name
    optional    string    body    -
  --queueName
    optional    string    body    Name of the DLI queue associated with the script
  --type
    optional    string    body    Script type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLF UpdateScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLF UpdateScript --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configuration": "string",
    "connectionName": "string",
    "content": "string",
    "database": "string",
    "directory": "string",
    "name": "string",
    "queueName": "string",
    "type": "FlinkSQL"
  },
  "path": {
    "project_id": "value",
    "script_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLF UpdateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
