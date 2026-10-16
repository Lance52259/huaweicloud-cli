# Add

Add

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/fullsql/task/add`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at
    required    integer    body    end time (Unix timestamp), unit: milliseconds
  --instance_id
    required    string    body    Instance ID
  --start_at
    required    integer    body    start time (Unix timestamp), unit: milliseconds
  --db_list
    optional    string    body    database, can be combined, separated by commas
  --keyword
    optional    string    body    keyword, can be combined, separated by commas
  --node_id
    optional    string    body    Node ID
  --operation_list
    optional    string    body    operation type, can be combined, separated by commas
  --sql_template_ids
    optional    string    body    SQL template ID, can be combined, separated by commas
  --status_list
    optional    string    body    execution status, can be combined, separated by commas (0: success, 1: failure)
  --thread_id_list
    optional    string    body    thread ID, can be combined, separated by commas
  --trx_id_list
    optional    string    body    transaction ID, can be combined, separated by commas
  --user_list
    optional    string    body    username, can be combined, separated by commas
```

## Examples

1. Run `hcloud DAS Add --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS Add --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "db_list": "value",
    "end_at": 1,
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "operation_list": "value",
    "sql_template_ids": "value",
    "start_at": 1,
    "status_list": "value",
    "thread_id_list": "value",
    "trx_id_list": "value",
    "user_list": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS Add --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
