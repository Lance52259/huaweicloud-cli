# AddTasksNew

Create full sql parse task

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/fullsql/task/add-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at
    required    integer    body    End time (Unix timestamp), in milliseconds
  --instance_id
    required    string    body    Instance ID, unique identifier of the instance
  --start_at
    required    integer    body    Start time (Unix timestamp), in milliseconds
  --db_list
    optional    string    body    Database, can be combined, separated by commas
  --keyword
    optional    string    body    Keywords
  --node_id
    optional    string    body    Node ID, unique identifier of the instance node
  --operation_list
    optional    string    body    Operation type, can be combined, separated by commas
  --sql_template_ids
    optional    string    body    SQLTemplate ID
  --status_list
    optional    string    body    Execution status, can be combined, separated by commas
  --thread_id_list
    optional    string    body    Thread ID
  --trx_id_list
    optional    string    body    Transaction ID
  --user_list
    optional    string    body    Username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS AddTasksNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS AddTasksNew --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS AddTasksNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
