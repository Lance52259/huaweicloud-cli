# ShowBackgroundTask

This API is used to query a specified background task.

- Service: Kafka (Kafka)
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
    required    string    path    Instance ID.
  --task_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud Kafka ShowBackgroundTask --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  "task_count": "1",
  "tasks": [
    {
      "created_at": "2020-06-15T08:55:53.606Z",
      "id": "8abfa7b272adc5b40172b73130065ae7",
      "name": "bindInstancePublicIp",
      "params": "{\"public_ip_id\":\"1aea7aed-e7d8-40ea-b3de-6f3ee9d5db9f\",\"public_ip_address\":\"100.93.2.18\",\"enable_public_ip\":true}",
      "status": "SUCCESS",
      "updated_at": "2020-06-15T08:55:56.600Z",
      "user_id": "3df5acbc24a54fadb62a043c9000a307",
      "user_name": "paas_dms"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
