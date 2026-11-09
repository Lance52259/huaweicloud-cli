# ListTasks

This API is used to query a task list.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fdi/instances/{{instance_id}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --datasource_id
    optional    string    query    Source or Data source ID at the destination. This parameter can be left empty.
  --execute_status
    optional    string    query    Execution status. This parameter can be left empty.
     - UNSTARTED
     - WAITING
     - RUNNING
     - SUCCESS
     - CANCELLED
     - ERROR
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum value is 999. If the value exceeds 999, only 999 items are returned.
  --offset
    optional    integer    query    Offset of pagination in pagination query. The query starts from this offset. If the offset is less than 0, the value is automatically converted to 0.
  --sort_field
    optional    string    query    Sorting criteria for the query.
     - CREATED_DATE
     - STATUS
  --sort_type
    optional    string    query    Sorting type. This parameter can be left empty.
     - ASC (ascending order)
     - DESC (descending order)
  --source_app_id
    optional    string    query    ID of the integration application to which the source data source belongs. This parameter can be left empty.
  --source_datasource_id
    optional    string    query    Data source ID at the source. This parameter can be left empty.
  --status
    optional    integer    query    Task status. This parameter can be left empty.
     - 0 (stopped or not started)
     - 1 (running)
  --taks_name
    optional    string    query    Task name for fuzzy match. This parameter can be left empty.
  --target_app_id
    optional    string    query    ID of the integration application to which the destination data source belongs. This parameter can be left empty.
  --target_datasource_id
    optional    string    query    Data source ID at the destination. This parameter can be left empty.
  --task_id
    optional    string    query    Task ID. This parameter can be left empty.
  --task_mode
    optional    string    query    Task mode. If the value is left empty, all tasks are queried.
     - NORMAL (common task)
     - CDC (composite task)
     - FLOW (orchestration task)
  --task_tag
    optional    string    query    Task tag. This parameter can be left empty.
  --task_type
    optional    string    query    Task type.
     - realtime (real-time)
     - timing (scheduled)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "datasource_id": "value",
    "execute_status": "value",
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "sort_type": "value",
    "source_app_id": "value",
    "source_datasource_id": "value",
    "status": 1,
    "taks_name": "value",
    "target_app_id": "value",
    "target_datasource_id": "value",
    "task_id": "value",
    "task_mode": "value",
    "task_tag": "value",
    "task_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  entities.[N].created_date
    string    Time when the task was created.
  entities.[N].enterprise_project_id
    string    Enterprise project ID.
  entities.[N].execute_status
    string    Task execution status.
     - UNSTARTED
     - WAITING
     - RUNNING
     - SUCCESS
     - CANCELLED
     - ERROR
  entities.[N].ext_type
    string    Composite task type. This parameter can be left empty.
  entities.[N].last_modified_time
    integer    Last modification time.
  entities.[N].source_app_id
    string    ID of the application to which the source data source belongs.
  entities.[N].source_instance_id
    string    ID of the source instance.
  entities.[N].status
    integer    Task status.
     - 0: stopped/not started
     - 1: running
  entities.[N].target_app_id
    string    ID of the application to which the destination data source belongs.
  entities.[N].target_instance_id
    string    ID of the destination instance.
  entities.[N].task_id
    string    Task ID.
  entities.[N].task_name
    string    Task name.
  entities.[N].task_tag
    string    Task tag.
  entities.[N].task_type
    string    Task type.
     - REALTIME (real-time)
     - TIMING (scheduled)
  entities.[N].version
    string    Task version.
  size
    integer    Number of tasks on the current page returned after the task list is queried.
  total
    integer    Total number of tasks in a task list queried.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
