# ListTasksBySqlTemplateId

Search full sql by template id

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/fullsql/tasks/query-by-sql-template-id`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    body    Instance ID, unique identifier of the instance
  --sql_template_id
    required    string    body    SQLTemplate ID
  --cur_page
    optional    integer    body    Current page number
  --node_id
    optional    string    body    Node ID, unique identifier of the instance node
  --page_size
    optional    integer    body    Number of records per page
  --range_left
    optional    integer    body    The left interval for querying the start and end time
  --range_right
    optional    integer    body    Query the right interval of the start and end time
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListTasksBySqlTemplateId --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListTasksBySqlTemplateId --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cur_page": 1,
    "instance_id": "12345",
    "node_id": "node-123",
    "page_size": 20,
    "range_left": 1640995200000,
    "range_right": 1641081599000,
    "sql_template_id": "12345"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListTasksBySqlTemplateId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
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
