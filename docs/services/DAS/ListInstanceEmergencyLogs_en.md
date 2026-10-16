# ListInstanceEmergencyLogs

query instance emergency log

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/query-emergency-log`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --cur_page
    optional    integer    query    Current page number
  --end_time
    optional    integer    query    end time (Unix timestamp, milliseconds)
  --node_id
    optional    string    query    Node ID
  --per_page
    optional    integer    query    Number of records per page
  --start_time
    optional    integer    query    start time (Unix timestamp, milliseconds)
```

## Examples

1. Run `hcloud DAS ListInstanceEmergencyLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListInstanceEmergencyLogs --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "cur_page": 1,
    "end_time": 1,
    "node_id": "value",
    "per_page": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DAS ListInstanceEmergencyLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  data.[N].id
    integer    ID
  data.[N].execute_sql
    string    execute SQL
  data.[N].create_at
    integer    Creation time
  object_type
    string    object type
  collect_date
    string    collection time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
