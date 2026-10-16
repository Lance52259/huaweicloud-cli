# BatchAddFullSqlTasks

Batch create full sql parse task

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/fullsql/task/batch-add`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --query_reqs.[N].end_at
    required    integer    body    End time (Unix timestamp), in milliseconds
  --query_reqs.[N].instance_id
    required    string    body    Instance ID, unique identifier of the instance
  --query_reqs.[N].start_at
    required    integer    body    Start time (Unix timestamp), in milliseconds
  --query_reqs.[N].db_list
    optional    string    body    Database, can be combined, separated by commas
  --query_reqs.[N].keyword
    optional    string    body    Keywords
  --query_reqs.[N].node_id
    optional    string    body    Node ID, unique identifier of the instance node
  --query_reqs.[N].operation_list
    optional    string    body    Operation type, can be combined, separated by commas
  --query_reqs.[N].sql_template_ids
    optional    string    body    SQLTemplate ID
  --query_reqs.[N].status_list
    optional    string    body    Execution status, can be combined, separated by commas
  --query_reqs.[N].thread_id_list
    optional    string    body    Thread ID
  --query_reqs.[N].trx_id_list
    optional    string    body    Transaction ID
  --query_reqs.[N].user_list
    optional    string    body    Username
```

## Examples

1. Run `hcloud DAS BatchAddFullSqlTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS BatchAddFullSqlTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "query_reqs": [
      {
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
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS BatchAddFullSqlTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  ids.[N]
    array<integer>    Task ID list
  total
    integer    Total count
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
