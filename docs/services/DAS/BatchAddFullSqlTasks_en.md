# BatchAddFullSqlTasks

Batch create full sql parse task

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/fullsql/task/batch-add`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS BatchAddFullSqlTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS BatchAddFullSqlTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "query_reqs": [
      {
        "db_list": "test_db",
        "end_at": 1641081599000,
        "instance_id": "12345",
        "keyword": "SELECT",
        "node_id": "node-123",
        "operation_list": "SELECT",
        "sql_template_ids": "12345",
        "start_at": 1640995200000,
        "status_list": "success",
        "thread_id_list": "123",
        "trx_id_list": "456",
        "user_list": "root"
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
hcloud DAS BatchAddFullSqlTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
