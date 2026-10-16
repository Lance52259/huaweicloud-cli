# ShowBackgroundTaskProgress

This API is used to query the change progress of a specified instance in a background task.

- Service: Kafka (Kafka)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/tasks/{{task_id}}/progress`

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
    required    string    path    **Definition**
    Task ID.
    **Constraints**
    The progress can be queried only during Kafka capacity expansion.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud Kafka ShowBackgroundTaskProgress --cli-profile=profileName --project_id=value --instance_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  progress_percentage
    integer    **Definition**
    Progress.
    **Range**
    N/A
  remain_time
    integer    **Definition**
    Remaining time.
    **Range**
    N/A
  step_list.[N].name
    string    **Definition**
    Task name.
    **Range**
    N/A
  step_list.[N].statue
    string    **Definition**
    Task status.
    **Range**
    - **COMPLETED**
    - **IN_PROGRESS**
    - **FAILED**
    - **WAITING**
  step_list.[N].start_time
    integer    **Definition**
    Start time.
    **Range**
    N/A
  step_list.[N].end_time
    integer    **Definition**
    End time.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "progress_percentage": 100,
  "remain_time": 0,
  "step_list": [
    {
      "end_time": 1763350111208,
      "name": "pre_check",
      "start_time": 1763350067752,
      "statue": "COMPLETED"
    },
    {
      "end_time": 1763350189383,
      "name": "disk_expansion",
      "start_time": 1763350111326,
      "statue": "COMPLETED"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
