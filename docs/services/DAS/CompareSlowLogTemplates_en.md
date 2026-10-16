# CompareSlowLogTemplates

compare slow log template list

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/contrast-slow-log-tpl-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --base_line_end_time
    optional    integer    body    baseline date end time (Unix timestamp), unit: milliseconds
  --base_line_start_time
    optional    integer    body    baseline date start time (Unix timestamp), unit: milliseconds
  --comparative_end_time
    optional    integer    body    comparison date end time (Unix timestamp), unit: milliseconds
  --comparative_start_time
    optional    integer    body    comparison date start time (Unix timestamp), unit: milliseconds
  --cur_page
    optional    integer    body    Page number
  --per_page
    optional    integer    body    Number of records per page
```

## Examples

1. Run `hcloud DAS CompareSlowLogTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CompareSlowLogTemplates --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "base_line_end_time": 1,
    "base_line_start_time": 1,
    "comparative_end_time": 1,
    "comparative_start_time": 1,
    "cur_page": 1,
    "per_page": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS CompareSlowLogTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  contrasts.[N].template_of_pre_day.[N].sql_template
    string    SQL template
  contrasts.[N].template_of_pre_day.[N].sql_template_id
    string    SQL template ID
  contrasts.[N].template_of_pre_day.[N].sql_sample
    string    SQL sample
  contrasts.[N].template_of_pre_day.[N].sql_sample_user
    string    SQL sample execute user
  contrasts.[N].template_of_pre_day.[N].db_names.[N]
    array<string>    Database name
  contrasts.[N].template_of_pre_day.[N].execute_count
    integer    Number of executions
  contrasts.[N].template_of_pre_day.[N].avg_execute_time
    number    Average execution duration (ms)
  contrasts.[N].template_of_pre_day.[N].max_execute_time
    number    Max. execution duration (ms)
  contrasts.[N].template_of_pre_day.[N].avg_lock_wait_time
    number    Average lock wait time (ms)
  contrasts.[N].template_of_pre_day.[N].max_lock_wait_time
    number    Max. lock wait time (ms)
  contrasts.[N].template_of_pre_day.[N].avg_rows_examined
    number    Average rows scanned
  contrasts.[N].template_of_pre_day.[N].max_rows_examined
    number    Max. number of rows scanned
  contrasts.[N].template_of_pre_day.[N].avg_rows_sent
    number    Average number of rows returned
  contrasts.[N].template_of_pre_day.[N].max_rows_sent
    number    Max. number of rows returned
  contrasts.[N].template_of_cur_day.[N].sql_template
    string    SQL template
  contrasts.[N].template_of_cur_day.[N].sql_template_id
    string    SQL template ID
  contrasts.[N].template_of_cur_day.[N].sql_sample
    string    SQL sample
  contrasts.[N].template_of_cur_day.[N].sql_sample_user
    string    SQL sample execute user
  contrasts.[N].template_of_cur_day.[N].db_names.[N]
    array<string>    Database name
  contrasts.[N].template_of_cur_day.[N].execute_count
    integer    Number of executions
  contrasts.[N].template_of_cur_day.[N].avg_execute_time
    number    Average execution duration (ms)
  contrasts.[N].template_of_cur_day.[N].max_execute_time
    number    Max. execution duration (ms)
  contrasts.[N].template_of_cur_day.[N].avg_lock_wait_time
    number    Average lock wait time (ms)
  contrasts.[N].template_of_cur_day.[N].max_lock_wait_time
    number    Max. lock wait time (ms)
  contrasts.[N].template_of_cur_day.[N].avg_rows_examined
    number    Average rows scanned
  contrasts.[N].template_of_cur_day.[N].max_rows_examined
    number    Max. number of rows scanned
  contrasts.[N].template_of_cur_day.[N].avg_rows_sent
    number    Average number of rows returned
  contrasts.[N].template_of_cur_day.[N].max_rows_sent
    number    Max. number of rows returned
  contrasts.[N].execute_time_increase
    boolean    whether execution time has increased
  contrasts.[N].lock_wait_increase
    boolean    whether lock wait time has increased
  contrasts.[N].new_template
    boolean    whether new template added
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "contrasts": [
    {
      "execute_time_increase": true,
      "lock_wait_increase": true,
      "new_template": true,
      "template_of_cur_day": [
        {
          "avg_execute_time": 0,
          "avg_lock_wait_time": 0,
          "avg_rows_examined": 0,
          "avg_rows_sent": 0,
          "db_names": [
            "string"
          ],
          "execute_count": 0,
          "max_execute_time": 0,
          "max_lock_wait_time": 0,
          "max_rows_examined": 0,
          "max_rows_sent": 0,
          "sql_sample": "string",
          "sql_sample_user": "string",
          "sql_template": "string",
          "sql_template_id": "string"
        }
      ],
      "template_of_pre_day": [
        {
          "avg_execute_time": 0,
          "avg_lock_wait_time": 0,
          "avg_rows_examined": 0,
          "avg_rows_sent": 0,
          "db_names": [
            "string"
          ],
          "execute_count": 0,
          "max_execute_time": 0,
          "max_lock_wait_time": 0,
          "max_rows_examined": 0,
          "max_rows_sent": 0,
          "sql_sample": "string",
          "sql_sample_user": "string",
          "sql_template": "string",
          "sql_template_id": "string"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
