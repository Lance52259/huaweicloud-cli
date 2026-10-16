# ExportUserLoginInfoNew

Exports connection records. This API will be deprecated.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/connections/desktops/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud Workspace ExportUserLoginInfoNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportUserLoginInfoNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud Workspace ExportUserLoginInfoNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
