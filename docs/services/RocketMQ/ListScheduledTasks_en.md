# ListScheduledTasks

This API is used to query the scheduled task list of an instance.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/scheduled-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
    optional    string    query    **Definition**
    Time of a scheduled task where the query starts. The format is *YYYYMMDDHHmmss*.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --end_time
    optional    string    query    **Definition**
    Time of a scheduled task where the query ends. The format is *YYYYMMDDHHmmss*.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Number of scheduled tasks to be queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --start
    optional    string    query    **Definition**
    No. of the scheduled task to start the query.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud RocketMQ ListScheduledTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ ListScheduledTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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
    "start": "value"
  }
}
```

```bash
hcloud RocketMQ ListScheduledTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_count
    integer    **Definition**
    Total number of tasks.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  jobs.[N].id
    string    **Definition**
    Task ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  jobs.[N].name
    string    **Definition**
    Task name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  jobs.[N].user_name
    string    **Definition**
    Username.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  jobs.[N].user_id
    string    **Definition**
    User ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  jobs.[N].params
    string    **Definition**
    Task parameter.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  jobs.[N].status
    string    **Definition**
    Task status.
    **Constraints**
    N/A
    **Range**
    - **CREATED**: The scheduled task is created.
    - **SUCCESS**: The scheduled task is successful.
    - **FAILED**: The scheduled task fails.
    - **DELETED**: The scheduled task is deleted.
    - **EXECUTING**: The scheduled task is being executed.
    - **CANCELLED**: The scheduled task is canceled.
    **Default Value**
    N/A
  jobs.[N].created_at
    string    **Definition**
    Creation time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  jobs.[N].updated_at
    string    **Definition**
    Update time.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  jobs.[N].schedule_at
    string    **Definition**
    Time when a scheduled task is executed.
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
  "job_count": 2,
  "jobs": [
    {
      "created_at": "2023-06-09T03:23:12.702Z",
      "id": "ff808082889e267601889e2df7be0013",
      "name": "jobName",
      "params": "{\"reassignment_topics\":\"[topic-1]\"}",
      "schedule_at": "2023-06-08T05:08:26.000Z",
      "status": "SUCCESS",
      "updated_at": "2023-06-09T03:35:00.067Z",
      "user_id": "0b01fbb53600d4671fa8c00673c71260",
      "user_name": "paas_dms_03"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
