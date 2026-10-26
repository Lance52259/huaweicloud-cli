# ListBackgroundTasks

This API is used to list background tasks of an instance.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --begin_time
    optional    string    query    Time of task where the query starts. The format is YYYYMMDDHHmmss.
  --end_time
    optional    string    query    Time of task where the query ends. The format is YYYYMMDDHHmmss.
  --limit
    optional    integer    query    Number of tasks to be queried.
  --start
    optional    integer    query    ID of the task where the query starts.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Kafka ListBackgroundTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Kafka ListBackgroundTasks --skeleton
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
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Kafka ListBackgroundTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_count
    string    **Definition**
    Number of tasks.
    **Range**
    N/A
  tasks.[N].id
    string    **Definition**
    Task ID.
    **Range**
    N/A
  tasks.[N].name
    string    **Definition**
    Task name.
    **Range**
    N/A
  tasks.[N].user_name
    string    **Definition**
    Username.
    **Range**
    N/A
  tasks.[N].user_id
    string    **Definition**
    User ID.
    **Range**
    N/A
  tasks.[N].params
    string    **Definition**
    Task parameters.
    **Range**
    N/A
  tasks.[N].status
    string    **Definition**
    Task status.
    **Range**
    - **CREATED**: The background task is created.
    - **SUCCESS**: The background task is successful.
    - **FAILED**: The background task fails.
    - **DELETED**: The background task is deleted.
    - **EXECUTING**: The background task is being executed.
    - **CANCELLED**: The scheduled task is canceled.
  tasks.[N].created_at
    string    **Definition**
    Start time.
    **Range**
    N/A
  tasks.[N].updated_at
    string    **Definition**
    End time.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_count": "4",
  "tasks": [
    {
      "created_at": "2020-05-15T03:19:51.046Z",
      "id": "8abfa7b372160bfd0172165864064079",
      "name": "modifyAutoTopic",
      "params": "{\"old_auto_status\":true,\"new_auto_status\":false}",
      "status": "EXECUTING",
      "updated_at": "2020-05-15T03:19:51.065Z",
      "user_id": "3df5acbc24a54fadb62a043c9000a307",
      "user_name": "paas_dms"
    },
    {
      "created_at": "2020-05-15T03:17:17.176Z",
      "id": "8abfa7b372160bfd017216560af83e6e",
      "name": "changeRetentionPolicy",
      "params": "{\"new_retention_policy\":\"produce_reject\",\"origin_retention_policy\":\"time_base\"}",
      "status": "SUCCESS",
      "updated_at": "2020-05-15T03:17:22.162Z",
      "user_id": "3df5acbc24a54fadb62a043c9000a307",
      "user_name": "paas_dms"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
