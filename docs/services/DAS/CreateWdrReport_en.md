# CreateWdrReport

Trigger WDR

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/wdr/trigger-wdr`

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
  --node_id
    required    string    body    Instance Node ID, unique identifier of the instance node
  --start_snapshot_id
    required    integer    body    WDR snapshot start ID
  --time_zone
    required    string    body    time zone, eg Asia/Shanghai
```

## Examples

1. Run `hcloud DAS CreateWdrReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateWdrReport --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "end_snapshot_id": 1,
    "node_id": "value",
    "start_snapshot_id": 1,
    "time_zone": "value"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CreateWdrReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Operation result
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
