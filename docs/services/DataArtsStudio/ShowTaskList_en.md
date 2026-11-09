# ShowTaskList

Querying the Collection Task List

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/metadata/tasks/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --bucket_name
    optional    string    body    bucket name
  --data_connection_id
    optional    string    body    data connection id
  --data_source_type
    optional    string    body    data source type
  --directory_id
    optional    string    body    directory id
  --end_time
    optional    string    body    end time
  --limit
    optional    integer    body    pagination parameter limit,default:10
  --name
    optional    string    body    task name
  --offset
    optional    integer    body    pagination parameter, default:0
  --start_time
    optional    string    body    start time
  --user_name
    optional    string    body    create user name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowTaskList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowTaskList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "bucket_name": "string",
    "data_connection_id": "string",
    "data_source_type": "string",
    "directory_id": "string",
    "end_time": "string",
    "limit": 0,
    "name": "string",
    "offset": 0,
    "start_time": "string",
    "user_name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowTaskList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Query the number of collection tasks
  total_records
    integer    Number of collection tasks created under the same projectId
  max_records
    integer    The number of collection tasks allowed to be created under the same projectId
  resources.[N].id
    string    id
  resources.[N].name
    string    name
  resources.[N].description
    string    description
  resources.[N].user_id
    string    user id
  resources.[N].create_time
    string    create time
  resources.[N].project_id
    string    project id
  resources.[N].dir_id
    string    dir id
  resources.[N].schedule_config.cron_expression
    string    cron_expression
  resources.[N].schedule_config.end_time
    string    end time
  resources.[N].schedule_config.max_time_out
    integer    max time out
  resources.[N].schedule_config.interval
    string    interval
  resources.[N].schedule_config.schedule_type
    string    schedule type
  resources.[N].schedule_config.start_time
    string    start time
  resources.[N].schedule_config.job_id
    integer    job id
  resources.[N].schedule_config.enabled
    integer    enabled
  resources.[N].parameter_config.[N].description
    string    description
  resources.[N].parameter_config.[N].type
    string    type
  resources.[N].parameter_config.[N].task_id
    string    task id
  resources.[N].update_time
    string    update time
  resources.[N].user_name
    string    user name
  resources.[N].path
    string    path
  resources.[N].last_run_time
    string    last run time
  resources.[N].start_time
    string    start time
  resources.[N].end_time
    string    end time
  resources.[N].next_run_time
    string    next run time
  resources.[N].duty_person
    string    duty person
  resources.[N].update_type
    string    update type
  resources.[N].data_source_type
    string    data source type
  resources.[N].task_config
    object    task config,Map<String, Object>
  resources.[N].data_source_workspace_id
    string    data source workspace id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "max_records": 100,
  "resources": [
    {
      "create_time": "1663722819809",
      "data_source_type": "HIVE",
      "data_source_workspace_id": null,
      "description": null,
      "dir_id": "0",
      "duty_person": "user_demo",
      "end_time": "0",
      "id": "8a948047835b945101835d9b90e1010f",
      "last_run_time": "1663723446000",
      "name": "hive921",
      "next_run_time": "0",
      "parameter_config": [],
      "path": null,
      "project_id": null,
      "schedule_config": [
        {
          "cron_expression": null,
          "enabled": 4,
          "end_time": null,
          "interval": null,
          "job_id": 262070,
          "max_time_out": 60,
          "schedule_type": "RUN_ONCE",
          "start_time": null
        }
      ],
      "start_time": "0",
      "task_config": [],
      "update_time": "1663722819809",
      "update_type": null,
      "user_id": "0833a573fe80d5401f6dc010a775569a",
      "user_name": "user_demo"
    }
  ],
  "total_records": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
