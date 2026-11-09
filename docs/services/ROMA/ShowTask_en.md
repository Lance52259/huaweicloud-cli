# ShowTask

This API is used to query the information about a specified task based on the task ID.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/tasks/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --task_id
    required    string    path    Task ID, the unique identifier of a task.
```

## Examples

```bash
hcloud ROMA ShowTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task.created_date
    integer    Date created.
  task.description
    string    Description.
  task.last_modified_date
    integer    Last modification time.
  task.project_id
    string    Project ID.
  task.source_app_id
    string    ID of the integration application to which the source data source belongs.
  task.source_app_name
    string    Name of the integration application to which the source data source belongs.
  task.source_datasource_id
    string    Data source ID at the source.
  task.source_datasource_name
    string    Name of the source data source.
  task.status
    string    Task status.
     - stopped
     - running
  task.target_app_id
    string    ID of the integration application to which the destination data source belongs.
  task.target_app_name
    string    Name of the integration application to which the destination data source belongs.
  task.target_datasource_id
    string    Data source ID at the destination.
  task.target_datasource_name
    string    Name of the destination data source.
  task.task_id
    string    Task ID. This parameter can be left empty.
  task.task_name
    string    Task name. The value contains 3 to 100 characters, consisting of only letters, digits, periods (.), underscores (_), and hyphens (-). The value must start with a letter or digit.
  task.task_tag
    string    Task tag, which can contain only letters, digits, hyphens (-), and underscores (_).
  task.task_type
    string    Task type.
     - realtime (real-time)
     - timing (scheduled)
  task_detail
    string    Task details. For details about the parameter structure, see Data Integration Parameter Description > RawFormDataResponse in the Appendix.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
