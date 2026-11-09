# CreateCompareTask

This API is used to create a comparison task

- Service: DRS (DRS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/jobs/create-compare-task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    body    Task ID.
  --data_level_compare_info.compare_mode
    optional    string    body    Data-level comparison. If the value is empty, the object information needs to be transferred in compare_object_infos or compare_object_infos_with_token. quick_comparison: indicates quick comparison, which can be used only by whitelisted users.
  --data_level_compare_info.compare_object_infos.[N].db_name
    optional    string    body    Database name.
  --data_level_compare_info.compare_object_infos.[N].table_name.[N]
    optional    array<string>    body    Table names in the database.
  --data_level_compare_info.compare_object_infos_with_token.[N].db_name
    optional    string    body    Database name.
  --data_level_compare_info.compare_object_infos_with_token.[N].table_name_with_token.[N].max_token
    optional    string    body    Max token of a table.
  --data_level_compare_info.compare_object_infos_with_token.[N].table_name_with_token.[N].min_token
    optional    string    body    Min token of a table.
  --data_level_compare_info.compare_object_infos_with_token.[N].table_name_with_token.[N].table_name
    optional    string    body    Table name.
  --data_level_compare_info.compare_type
    optional    string    body    Data-level comparison. lines: indicates row comparison. contents: value comparison.
  --data_level_compare_info.conflict_policy
    optional    string    body    Only one unfinished data-level comparison task can exist. This field determines how to process unfinished data-level comparison tasks. cancel: Cancel the task and create a new one. keep: Do not create a new task if the previous one is not complete.
  --data_level_compare_info.start_time
    optional    string    body    Start time of a comparison task. If the value is empty, the task is started immediately.
  --object_level_compare_type
    optional    string    body    Object-level comparison type. If the value is empty, the object-level comparison is not created. If both object_level_compare_type and data_level_compare_info are left empty, only the created comparison tasks are queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS CreateCompareTask/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS CreateCompareTask/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "data_level_compare_info": {
      "compare_mode": "quick_comparison",
      "compare_object_infos": [
        {
          "db_name": "string",
          "table_name": [
            {}
          ]
        }
      ],
      "compare_object_infos_with_token": [
        {
          "db_name": "string",
          "table_name_with_token": [
            {
              "max_token": "string",
              "min_token": "string",
              "table_name": "string"
            }
          ]
        }
      ],
      "compare_type": "lines",
      "conflict_policy": "keep",
      "start_time": "string"
    },
    "job_id": "string",
    "object_level_compare_type": "objects"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS CreateCompareTask/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Task ID.
  object_level_compare_create_result.compare_task_id
    string    After the comparison task is created, the ID of the comparison task is returned for querying the result of the comparison task.
  object_level_compare_create_result.error_code
    string    Error code
  object_level_compare_create_result.error_msg
    string    Error message.
  data_level_compare_create_result.compare_task_id
    string    After the comparison task is created, the ID of the comparison task is returned for querying the result of the comparison task.
  data_level_compare_create_result.error_code
    string    Error code
  data_level_compare_create_result.error_msg
    string    Error message.
  error_code
    string    Error code
  error_msg
    string    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_level_compare_create_result": {
    "compare_task_id": "08cad1f8-9de2-42fa-b8ce-6c36daf730f6"
  },
  "job_id": "94800607-3cd8-4f7d-a340-63a10f8jb502",
  "object_level_compare_create_result": {
    "compare_task_id": "dc1683d9-bdf2-4be9-967f-6ef0953369bc"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
