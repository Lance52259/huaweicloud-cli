# ListSqlTemplateComparisons

Query SQL template comparison list

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/fullsql/query-sql-tpl-cmp-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_at1
    required    integer    body    Compare date 1 End time, in milliseconds
  --end_at2
    required    integer    body    Compare date 2 End time, in milliseconds
  --instance_id
    required    string    body    Instance ID, unique identifier of the instance
  --start_at1
    required    integer    body    Comparison date 1 Start time, in milliseconds
  --start_at2
    required    integer    body    Compare date 2 Start time, in milliseconds
  --asc
    optional    boolean    body    Sort order
  --compare_type
    optional    string    body    Comparison type, time for time period comparison, node for node comparison, default is time
  --db_name_list.[N]
    optional    array<string>    body    Database name list
  --keyword
    optional    string    body    Keywords
  --node_id
    optional    string    body    Node ID, unique identifier of the instance node
  --node_id1
    optional    string    body    Node comparison party 1 ID, required in node mode
  --node_id2
    optional    string    body    Node comparison party 2 ID, required in node mode
  --operation
    optional    string    body    Operation type, can be combined, separated by commas
  --size
    optional    integer    body    Query count per request
  --sort
    optional    string    body    Sort field
  --sql_template_id
    optional    string    body    SQLTemplate ID
```

## Examples

1. Run `hcloud DAS ListSqlTemplateComparisons --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListSqlTemplateComparisons --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "asc": true,
    "compare_type": "value",
    "db_name_list": [
      {}
    ],
    "end_at1": 1,
    "end_at2": 1,
    "instance_id": "value",
    "keyword": "value",
    "node_id": "value",
    "node_id1": "value",
    "node_id2": "value",
    "operation": "value",
    "size": 1,
    "sort": "value",
    "sql_template_id": "value",
    "start_at1": 1,
    "start_at2": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListSqlTemplateComparisons --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.template_id
    string    SQLTemplate ID
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.sql_template
    string    sql template
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.sql_sample_string
    string    sql sample
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.db_names.[N]
    array<string>    Database list
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.db_name
    string    Database name
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.sql_type
    string    sql type
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.execute_num
    integer    Execution count
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.total_cost
    number    Total execution time ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.avg_cost
    number    Average execution time ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.max_cost
    number    Maximum execution time ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.avg_rows_sent
    number    Average return rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.max_rows_sent
    number    Maximum return rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.avg_rows_affected
    number    Average affected rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.max_rows_affected
    number    Maximum affected rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.avg_lock_time
    number    Average lock wait time
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.max_lock_time
    number    Maximum lock wait time
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.total_rows_examined
    number    Total scan rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.avg_rows_examined
    number    Average scan rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.max_rows_examined
    number    Maximum scan rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.total_cost_ratio
    string    Execution time ratio
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.total_examined_ratio
    string    Scan rows ratio
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto1.execute_num_ratio
    string    Execution count ratio
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.template_id
    string    SQLTemplate ID
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.sql_template
    string    sql template
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.sql_sample_string
    string    sql sample
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.db_names.[N]
    array<string>    Database list
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.db_name
    string    Database name
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.sql_type
    string    sql type
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.execute_num
    integer    Execution count
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.total_cost
    number    Total execution time ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.avg_cost
    number    Average execution time ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.max_cost
    number    Maximum execution time ms
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.avg_rows_sent
    number    Average return rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.max_rows_sent
    number    Maximum return rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.avg_rows_affected
    number    Average affected rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.max_rows_affected
    number    Maximum affected rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.avg_lock_time
    number    Average lock wait time
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.max_lock_time
    number    Maximum lock wait time
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.total_rows_examined
    number    Total scan rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.avg_rows_examined
    number    Average scan rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.max_rows_examined
    number    Maximum scan rows
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.total_cost_ratio
    string    Execution time ratio
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.total_examined_ratio
    string    Scan rows ratio
  sql_tpl_cmp_dto_list.[N].sql_tpl_dto2.execute_num_ratio
    string    Execution count ratio
  sql_tpl_cmp_dto_list.[N].new
    boolean    is new
  sql_tpl_cmp_dto_list.[N].execute_time_increase
    boolean    Is there an increase in execution time
  sql_tpl_cmp_dto_list.[N].lock_wait_increase
    boolean    Is there an increase in Lock wait time
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
