# ListTrainingJobTasks

This API is used to query the instance IP address and node IP address of a training job. You can use the **schedule_count** parameter to query the instance information of a specific scheduling.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/tasks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    **Definition**: Training job ID. For details, see [Obtaining Training Jobs](ListTrainingJobs.xml).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --schedule_count
    optional    integer    query    Number of the scheduling of a training job.
```

## Examples

```bash
hcloud ModelArts ListTrainingJobTasks --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].task
    string    **Definition**: Instance name.
    **Range**: N/A.
  [N].ip
    string    **Definition**: Instance IP address.
    **Range**: N/A.
  [N].host_ip
    string    **Definition**: IP address of the node where the instance is located.
    **Range**: N/A.
  [N].schedule_count
    integer    **Definition**: Number of the scheduling that the instance belongs to.
    **Range**: N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "host_ip": "192.168.0.1",
    "ip": "172.0.0.1",
    "schedule_count": 1,
    "task": "worker-0"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
