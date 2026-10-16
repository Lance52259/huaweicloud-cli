# UpdateTaskInfo

Edit Collection Task

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v3/{{project_id}}/metadata/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio workspace ID
  --task_id
    required    string    path    taskId
  --data_source_type
    required    string    body    data source type
  --dir_id
    required    string    body    dir id
  --name
    required    string    body    name
  --task_config
    required    object    body    task config,Map<String, Object>
  --user_id
    required    string    body    user id
  --create_time
    optional    string    body    create time
  --data_source_workspace_id
    optional    string    body    data source workspace id
  --description
    optional    string    body    description
  --duty_person
    optional    string    body    duty person
  --end_time
    optional    string    body    end time
  --id
    optional    string    body    id
  --last_run_time
    optional    string    body    last run time
  --next_run_time
    optional    string    body    next run time
  --parameter_config.[N].description
    optional    string    body    description
  --parameter_config.[N].task_id
    optional    string    body    task id
  --parameter_config.[N].type
    optional    string    body    type
  --path
    optional    string    body    path
  --project_id
    optional    string    body    project id
  --schedule_config.cron_expression
    optional    string    body    cron_expression
  --schedule_config.enabled
    optional    integer    body    enabled
  --schedule_config.end_time
    optional    string    body    end time
  --schedule_config.interval
    optional    string    body    interval
  --schedule_config.job_id
    optional    integer    body    job id
  --schedule_config.max_time_out
    optional    integer    body    max time out
  --schedule_config.schedule_type
    optional    string    body    schedule type
  --schedule_config.start_time
    optional    string    body    start time
  --start_time
    optional    string    body    start time
  --update_time
    optional    string    body    update time
  --update_type
    optional    string    body    update type
  --user_name
    optional    string    body    user name
```

## Examples

1. Run `hcloud DataArtsStudio UpdateTaskInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateTaskInfo --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "create_time": "value",
    "data_source_type": "value",
    "data_source_workspace_id": "value",
    "description": "value",
    "dir_id": "value",
    "duty_person": "value",
    "end_time": "value",
    "id": "value",
    "last_run_time": "value",
    "name": "value",
    "next_run_time": "value",
    "parameter_config": [
      {
        "description": "value",
        "task_id": "value",
        "type": "value"
      }
    ],
    "path": "value",
    "project_id": "value",
    "schedule_config": {
      "cron_expression": "value",
      "enabled": 1,
      "end_time": "value",
      "interval": "value",
      "job_id": 1,
      "max_time_out": 1,
      "schedule_type": "value",
      "start_time": "value"
    },
    "start_time": "value",
    "task_config": "value",
    "update_time": "value",
    "update_type": "value",
    "user_id": "value",
    "user_name": "value"
  },
  "path": {
    "project_id": "value",
    "task_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateTaskInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
