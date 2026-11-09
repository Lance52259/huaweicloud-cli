# CreateWdrReport

Trigger WDR

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/connections/{{connection_id}}/wdr/trigger-wdr`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CreateWdrReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CreateWdrReport --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_snapshot_id": 12346,
    "node_id": "node-123",
    "start_snapshot_id": 12345,
    "time_zone": "Asia/Shanghai"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS CreateWdrReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
