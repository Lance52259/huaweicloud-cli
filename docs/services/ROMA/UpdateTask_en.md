# UpdateTask

This API is used to update a common job.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/fdi/instances/{{instance_id}}/tasks/{{task_id}}`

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
  --task.source_datasource_id
    required    string    body    Data source ID at the source.
  --task.target_datasource_id
    required    string    body    Data source ID at the destination.
  --task.task_name
    required    string    body    Task name. The value contains 3 to 100 characters, consisting of only letters, digits, periods (.), underscores (_), and hyphens (-). The value must start with a letter or digit.
  --task.task_type
    required    string    body    Task type.
     - REALTIME (real-time)
     - TIMING (scheduled)
  --task_detail
    required    string    body    Task details. For details about the parameter structure, see Data Integration Parameter Description > RawFormDataRequest in the Appendix.
  --task.description
    optional    string    body    Description.
  --task.task_tag
    optional    string    body    Task tag, which can contain only letters, digits, hyphens (-), and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA UpdateTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA UpdateTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "task": {
      "description": "crate task",
      "source_datasource_id": "30969b205e8f4392a25fb321112d1753",
      "target_datasource_id": "30969b205e8f4392a25fb321112d1753",
      "task_name": "fdi_task_v2mysql-tomysql",
      "task_tag": "fdi_autotest",
      "task_type": "TIMING"
    },
    "task_detail": "string"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA UpdateTask --cli-profile=profileName --cli-jsonInput=request.json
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
