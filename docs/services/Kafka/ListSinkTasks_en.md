# ListSinkTasks

This API is used to list dumping tasks.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/connectors/{{connector_id}}/sink-tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Instance dump ID.
    
    For details, see the data returned by the API for [querying an instance](ShowInstance.xml).
```

## Examples

```bash
hcloud Kafka ListSinkTasks --cli-profile=profileName --project_id=value --connector_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tasks.[N].task_id
    string    Task ID.
  tasks.[N].task_name
    string    Name of the dumping task.
  tasks.[N].destination_type
    string    Type of the dumping task.
  tasks.[N].create_time
    integer    Time when the dumping task is created.
  tasks.[N].status
    string    **Definition**
    Dump task status.
    **Range**
    - **PAUSED**
    - **RUNNING**
    - **WAITING**
    - **RESTARTING**
  tasks.[N].topics
    string    Topic list or topic regular expression of the dumping task.
  total_number
    integer    Total number of dumping tasks.
  max_tasks
    integer    Maximum number of tasks.
  quota_tasks
    integer    Task quotas.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "max_tasks": 9,
  "quota_tasks": 10,
  "tasks": [
    {
      "create_time": 1592309487621,
      "destination_type": "OBS",
      "status": "RUNNING",
      "task_id": "2e148bed-3038-4617-8ade-b52e84a33eeb",
      "task_name": "obsTransfer-1122976956",
      "topics": "topic-test"
    }
  ],
  "total_number": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
