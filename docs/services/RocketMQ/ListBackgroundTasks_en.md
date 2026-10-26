# ListBackgroundTasks

This API is used to query a background task list of an instance.

- Service: RocketMQ (RocketMQ)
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
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --begin_time
    optional    string    query    **Definition**:
    Time of a task where the query starts. The format is YYYYMMDDHHmmss.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    N/A
  --end_time
    optional    string    query    **Definition**:
    Time of a task where the query ends. The format is YYYYMMDDHHmmss.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records to query.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --start
    optional    integer    query    **Definition**
    ID of the task where the query starts.
    **Constraints**
    N/A
    **Range**
    ≥ 0
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ ListBackgroundTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListBackgroundTasks --skeleton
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
hcloud RocketMQ ListBackgroundTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_count
    string    **Definition**
    Number of tasks.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tasks.[N].id
    string    **Definition**
    Task ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tasks.[N].name
    string    **Definition**
    Task name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tasks.[N].user_name
    string    **Definition**
    Username.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tasks.[N].user_id
    string    **Definition**
    User ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tasks.[N].params
    string    **Definition**
    Task parameter.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tasks.[N].status
    string    **Definition**
    Task status.
    **Constraints**
    N/A
    **Range**
    - **CREATED**: The background task is created.
    - **SUCCESS**: The background task is successful.
    - **FAILED**: The background task fails.
    - **DELETED**: The background task is deleted.
    - **EXECUTING**: The background task is being executed.
    - **CANCELLED**: The scheduled task is canceled.
    **Default Value**
    N/A
  tasks.[N].created_at
    string    **Definition**
    Start time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  tasks.[N].updated_at
    string    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_count": "1",
  "tasks": [
    {
      "created_at": "2020-06-23T03:00:03.471Z",
      "id": "ff80808272dcc90f0172df1e490f41b0",
      "name": "bindInstancePublicIp",
      "params": "{\"public_ip_id\":\"06a13350-4305-4338-9f0e-6b322bb1413d\",\"public_ip_address\":\"xx.xx.xx.xx\",\"enable_public_ip\":true}",
      "status": "SUCCESS",
      "updated_at": "2020-06-23T03:00:08.130Z",
      "user_id": "xxxxxxxx93ff484a828144c6xxxxxxxx",
      "user_name": "dms_test"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
