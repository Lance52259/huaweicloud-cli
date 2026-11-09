# ListFullSqlTasksApi

Fullsql Tasks

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/fullsql/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    body    Instance ID
  --asc
    optional    boolean    body    sorting rule (true: ascending, false: descending)
  --create_at_left
    optional    integer    body    query left interval for creation time
  --create_at_right
    optional    integer    body    Query right interval for creation time
  --cur_page
    optional    integer    body    Current page number
  --db_name
    optional    string    body    database
  --keyword
    optional    string    body    keyword
  --node_id
    optional    string    body    Node ID
  --operation
    optional    string    body    operation
  --page_size
    optional    integer    body    Number of records per page
  --range_left
    optional    integer    body    query left interval for start and end time
  --range_right
    optional    integer    body    query right interval for start and end time
  --sort_field
    optional    string    body    Sort field（create_at, range_start_at, range_end_at）
  --sql_template_id
    optional    string    body    SQL template ID
  --status
    optional    string    body    execution status (0: success, 1: failure)
  --thread_id
    optional    string    body    Thread ID
  --trx_id
    optional    string    body    TransactionID
  --user
    optional    string    body    username
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListFullSqlTasksApi --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListFullSqlTasksApi --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asc": false,
    "create_at_left": 1763713601000,
    "create_at_right": 1763713931000,
    "cur_page": 1,
    "db_name": "",
    "instance_id": "bcfa975193f1402fa11a6d4fd6baf5fbin01",
    "keyword": "",
    "node_id": "",
    "operation": "",
    "page_size": 10,
    "range_left": 1763713601000,
    "range_right": 1763713931000,
    "sort_field": "create_at",
    "sql_template_id": "",
    "status": "",
    "thread_id": "",
    "trx_id": "",
    "user": ""
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListFullSqlTasksApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total count
  tasks.[N].id
    integer    Task ID
  tasks.[N].instance_id
    string    Instance ID
  tasks.[N].instance_name
    string    Instance name
  tasks.[N].node_id
    string    Node ID
  tasks.[N].domain_id
    string    Tenant ID
  tasks.[N].start_at
    integer    Start time (Unix timestamp), in milliseconds
  tasks.[N].end_at
    integer    End time (Unix timestamp), in milliseconds
  tasks.[N].batch_id
    string    Batch ID
  tasks.[N].user_list.[N]
    array<string>    Username
  tasks.[N].keyword.[N]
    array<string>    Keywords
  tasks.[N].db_list.[N]
    array<string>    Database
  tasks.[N].operation_list.[N]
    array<string>    Operation type
  tasks.[N].thread_id_list.[N]
    array<string>    Thread ID
  tasks.[N].trx_id_list.[N]
    array<string>    Transaction ID
  tasks.[N].status_list.[N]
    array<string>    Execution status
  tasks.[N].sql_template_ids.[N]
    array<string>    SQLTemplate ID
  tasks.[N].status
    integer    Task status
  tasks.[N].create_at
    integer    create at time（Unix timestamp）, ms
  tasks.[N].update_at
    integer    update at time（Unix timestamp），ms
  tasks.[N].progress
    number    progress
  tasks.[N].reason
    string    reason
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "tasks": [
    "string"
  ],
  "total": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
