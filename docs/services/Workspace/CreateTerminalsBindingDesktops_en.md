# CreateTerminalsBindingDesktops

Adds a terminal-desktop binding configuration.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/terminals/binding-desktops`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bind_list.[N].description
    optional    string    body    Description.
  --bind_list.[N].desktop_name
    optional    string    body    Desktop name, which is used for batch import.
  --bind_list.[N].line
    optional    integer    body    Line number, which is used for batch import.
  --bind_list.[N].mac
    optional    string    body    MAC address of the terminal.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateTerminalsBindingDesktops --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateTerminalsBindingDesktops --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bind_list": [
      {
        "description": "description",
        "desktop_name": "DESKTOP_NAME",
        "line": 0,
        "mac": "AA-BB-CC-DD-EE-FF"
      }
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
hcloud Workspace CreateTerminalsBindingDesktops --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "bind_result_list": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
