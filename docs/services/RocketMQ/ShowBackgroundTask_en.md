# ShowBackgroundTask

This API is used to query a specific record from background tasks.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/tasks/{{task_id}}`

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
  --task_id
    required    string    path    **Definition**:
    Task ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud RocketMQ ShowBackgroundTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
