# ListTasksByTaskId

Search full sql by task id

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/fullsql/task/query-by-task-id`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    query    Task ID
  --cur_page
    optional    integer    query    Page number
  --per_page
    optional    integer    query    Number of records per page
```

## Examples

```bash
hcloud DAS ListTasksByTaskId --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
