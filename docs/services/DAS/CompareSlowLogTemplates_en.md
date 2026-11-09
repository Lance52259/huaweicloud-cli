# CompareSlowLogTemplates

compare slow log template list

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/contrast-slow-log-tpl-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS CompareSlowLogTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS CompareSlowLogTemplates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "base_line_end_time": 1640995199000,
    "base_line_start_time": 1640908800000,
    "comparative_end_time": 1641081599000,
    "comparative_start_time": 1640995200000,
    "cur_page": 1,
    "per_page": 10
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS CompareSlowLogTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
