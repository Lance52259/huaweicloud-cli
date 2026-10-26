# ExportUserLoginInfoNew

Exports connection records. This API will be deprecated.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/connections/desktops/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --computer_name
    optional    string    query    Computer name, which is included in the OS information.
  --end_time
    optional    string    query    End time of the query. If this parameter is specified, all login records before the specified time are returned. An example format is 2016-08-20T21:11Z. If the start time is not empty, the end time is mandatory.
  --language
    optional    string    query    Language of the exported records, which is English by default.
    - **zh_CN**: Chinese
    - **en_US**: English
  --start_time
    optional    string    query    Start time of the query. If this parameter is specified, all login records after the specified time are returned. An example format is 2016-08-20T21:11Z. If the end time is not empty, the start time is mandatory.
  --terminal_type
    optional    string    query    OS type of the terminal used for logging in to a desktop.
  --user_name
    optional    string    query    Username for logging in to the desktop.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ExportUserLoginInfoNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportUserLoginInfoNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "computer_name": "value",
    "end_time": "value",
    "language": "value",
    "start_time": "value",
    "terminal_type": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ExportUserLoginInfoNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
