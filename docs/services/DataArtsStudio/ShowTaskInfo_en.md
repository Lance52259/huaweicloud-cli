# ShowTaskInfo

Metadata collection tasks APIs

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v3/{{project_id}}/metadata/tasks/{{task_id}}`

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
```

## Examples

```bash
hcloud DataArtsStudio ShowTaskInfo --cli-profile=profileName --project_id=value --workspace=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    id
  name
    string    name
  description
    string    description
  user_id
    string    user id
  create_time
    string    create time
  project_id
    string    project id
  dir_id
    string    dir id
  schedule_config.cron_expression
    string    cron_expression
  schedule_config.end_time
    string    end time
  schedule_config.max_time_out
    integer    max time out
  schedule_config.interval
    string    interval
  schedule_config.schedule_type
    string    schedule type
  schedule_config.start_time
    string    start time
  schedule_config.job_id
    integer    job id
  schedule_config.enabled
    integer    enabled
  parameter_config.[N].description
    string    description
  parameter_config.[N].type
    string    type
  parameter_config.[N].task_id
    string    task id
  update_time
    string    update time
  user_name
    string    user name
  path
    string    path
  last_run_time
    string    last run time
  start_time
    string    start time
  end_time
    string    end time
  next_run_time
    string    next run time
  duty_person
    string    duty person
  update_type
    string    update type
  data_source_type
    string    data source type
  task_config
    object    task config,Map<String, Object>
  data_source_workspace_id
    string    data source workspace id
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "1663573720930",
  "data_source_type": "HIVE",
  "data_source_workspace_id": null,
  "description": "",
  "dir_id": "0",
  "duty_person": "user_demo",
  "end_time": "0",
  "id": "8a9480ed8353e491018354b87f63009e",
  "last_run_time": "1663574072000",
  "name": "name",
  "next_run_time": "0",
  "parameter_config": [],
  "path": "",
  "project_id": null,
  "schedule_config": [
    {
      "cron_expression": null,
      "enabled": 4,
      "end_time": null,
      "interval": null,
      "job_id": 261593,
      "max_time_out": 60,
      "schedule_type": "RUN_ONCE",
      "start_time": null
    }
  ],
  "start_time": "0",
  "task_config": [],
  "update_time": "1663573720930",
  "update_type": null,
  "user_id": "0833a573fe80d5401f6dc010a775569a",
  "user_name": "user_demo"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
