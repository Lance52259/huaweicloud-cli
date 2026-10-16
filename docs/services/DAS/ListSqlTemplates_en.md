# ListSqlTemplates

Query SQL template list

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/fullsql/query-sql-tpl-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at
    required    integer    body    End time, Unix timestamp, in milliseconds
  --instance_id
    required    string    body    Instance ID, unique identifier of the instance
  --start_at
    required    integer    body    Start time, Unix timestamp, in milliseconds
  --asc
    optional    boolean    body    Sort order, true (ascending), false (descending)
  --db_name_list.[N]
    optional    array<string>    body    Database name list
  --keyword
    optional    string    body    Keywords
  --node_id
    optional    string    body    Node ID, unique identifier of the instance node
  --operation
    optional    string    body    Operation type, can be combined, separated by commas
  --size
    optional    integer    body    Quantity, default 30
  --sort
    optional    string    body    Sort field
  --sql_template_id
    optional    string    body    SQLTemplate ID
```

## Examples

1. Run `hcloud DAS ListSqlTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSqlTemplates --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "asc": true,
    "db_name_list": [
      {}
    ],
    "end_at": 1,
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "operation": "value",
    "size": 1,
    "sort": "value",
    "sql_template_id": "value",
    "start_at": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListSqlTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tpl_list.[N].template_id
    string    SQLTemplate ID
  tpl_list.[N].sql_template
    string    sql template
  tpl_list.[N].sql_sample_string
    string    sql sample
  tpl_list.[N].db_name
    string    Database name
  tpl_list.[N].db_names.[N]
    array<string>    Database list
  tpl_list.[N].sql_type
    string    SQL type
  tpl_list.[N].execute_num
    integer    Execution count
  tpl_list.[N].total_cost
    number    Total execution time ms
  tpl_list.[N].avg_cost
    number    Average execution time ms
  tpl_list.[N].max_cost
    number    Maximum execution time ms
  tpl_list.[N].avg_rows_sent
    number    Average return rows
  tpl_list.[N].max_rows_sent
    number    Maximum return rows
  tpl_list.[N].avg_rows_affected
    number    Average affected rows
  tpl_list.[N].max_rows_affected
    number    Maximum affected rows
  tpl_list.[N].avg_lock_time
    number    Average lock wait time
  tpl_list.[N].max_lock_time
    number    Maximum lock wait time
  tpl_list.[N].total_rows_examined
    number    Total scan rows
  tpl_list.[N].avg_rows_examined
    number    Average scan rows
  tpl_list.[N].max_rows_examined
    number    Maximum scan rows
  tpl_list.[N].tunable
    boolean    tunable
  tpl_list.[N].total_cost_ratio
    string    Execution time ratio
  tpl_list.[N].total_examined_ratio
    string    Scan rows ratio
  tpl_list.[N].execute_num_ratio
    string    Execution count ratio
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
