# InvokeWdrReport

Get WDR data

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/wdr/fetch-wdr`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Connection ID
  --end_snapshot_id
    required    integer    body    WDR snapshot end ID
  --start_snapshot_id
    required    integer    body    WDR snapshot start ID
  --node_id
    optional    string    body    Instance Node ID, unique identifier of the instance node
```

## Examples

1. Run `hcloud DAS InvokeWdrReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS InvokeWdrReport --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_snapshot_id": 1,
    "node_id": "value",
    "start_snapshot_id": 1
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS InvokeWdrReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_wdr
    string    Download address for the instance WDR report
  instance_wdr_name
    string    WDR Table name
  node_wdr_list.[N].node_wdr
    string    Download address for node WDR reports
  node_wdr_list.[N].node_name
    string    Node name
  wdr_status
    integer    WDR Status
  start_snapshot_id
    integer    WDR snapshot start ID
  end_snapshot_id
    integer    WDR snapshot end ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
