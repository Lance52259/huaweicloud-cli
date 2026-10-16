# BatchUpdateTasks

Batch Update Task by group_id or specific task_id.

- Service: OMS (OMS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/tasks/batch-update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_policy.[N].end
    required    string    body    The end time of traffic limiting. The format is hh:mm, for example, 12:03.
  --bandwidth_policy.[N].max_bandwidth
    required    integer    body    The maximum bandwidth allowed in a time segment. The unit is byte/s. The value ranges from 1,048,576 bytes/s (equivalent to 1 MB/s) to 209,715,200 bytes/s (equivalent to 200 MB/s).
  --bandwidth_policy.[N].start
    required    string    body    The start time of traffic limiting. The format is hh:mm, for example, 12:03.
  --group_id
    optional    string    body    Indicates the ID of a migration task group. All tasks in the task group are updated in batches.
    Either group_id or ids must be specified and cannot be specified at the same time.
  --ids.[N]
    optional    array<integer>    body    Indicates the ID of a migration task group. All tasks in the task group are updated in batches.
    Either group_id or ids must be specified and cannot be specified at the same time.
  --task_priority
    optional    string    body    Task priority configuration. There are three priority levels: high, medium, and low. Only the tasks that are waiting, paused, and failed can be modified.
    HIGH: high priority
    MEDIUM: medium-priority
    LOW: low priority
```

## Examples

1. Run `hcloud OMS BatchUpdateTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud OMS BatchUpdateTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bandwidth_policy": [
      {
        "end": "value",
        "max_bandwidth": 1,
        "start": "value"
      }
    ],
    "group_id": "value",
    "ids": [
      {}
    ],
    "task_priority": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OMS BatchUpdateTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
