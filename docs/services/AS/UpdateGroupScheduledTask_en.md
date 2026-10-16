# UpdateGroupScheduledTask

Modifying an AS Scheduled Task

- Service: AS (AS)
- API Version: v1
- Request: `PUT /autoscaling-api/v1/{{project_id}}/scaling-groups/{{scaling_group_id}}/scheduled-tasks/{{scheduled_task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the group ID.
  --scheduled_task_id
    required    string    path    Specifies an AS scheduled task ID.
  --instance_number.desire
    optional    integer    body    -
  --instance_number.max
    optional    integer    body    Specifies the maximum of instances for AS group. NOTE: At least one of the max and min is required.  If both max and min are specified, the min value  should be less than or equal to the max value.
  --instance_number.min
    optional    integer    body    Specifies the minimum of instances for AS group. NOTE: At least one of the max and min is required.  If both max and min are specified, the min value  should be less than or equal to the max value.
  --name
    optional    string    body    Specifies the AS scheduled task. The name contains only letters, digits, underscores (_), and hyphens (-), and cannot exceed 64 characters.
  --scheduled_policy.end_time
    optional    string    body    Specifies the end time of the scaling action triggered periodically. The time format complies with UTC.  When the scaling action is triggered periodically, the end time cannot be earlier than the current and start time. The time format is yyyy-MM-ddTHH:mmZ.
  --scheduled_policy.launch_time
    optional    string    body    Specifies the time when the scaling action is triggered. The time format complies with UTC. If recurrence_type is empty or null, the time format is yyyy-MM-ddTHH:mmZ. If recurrence_type is not empty, the time format is HH:mm.
  --scheduled_policy.recurrence_type
    optional    string    body    'Specifies the periodic triggering type. DAILY: indicates that the scaling action is triggered once a day. WEEKLY: indicates that the scaling action is triggered once a week. MONTHLY: indicates that the scaling action is triggered once a month.'
  --scheduled_policy.recurrence_value
    optional    string    body    Specifies the day when a periodic scaling action is triggered. If recurrence_type is set to DAILY, the value is null, indicating that the scaling action is triggered once a day. If recurrence_type is set to WEEKLY, the value ranges from 1 (Sunday) to 7 (Saturday). The digits refer to dates in each week and separated by a comma, such as 1,3,5. If recurrence_type is set to MONTHLY, the value ranges from 1 to 31. The digits refer to the dates in each month and separated by a comma, such as 1,10,13,28.
  --scheduled_policy.start_time
    optional    string    body    Specifies the start time of the scaling action triggered periodically. The time format complies with UTC. The default value is the local time. The time format is yyyy-MM-ddTHH:mmZ.
```

## Examples

1. Run `hcloud AS UpdateGroupScheduledTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS UpdateGroupScheduledTask --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_number": {
      "desire": 1,
      "max": 1,
      "min": 1
    },
    "name": "value",
    "scheduled_policy": {
      "end_time": "value",
      "launch_time": "value",
      "recurrence_type": "value",
      "recurrence_value": "value",
      "start_time": "value"
    }
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value",
    "scheduled_task_id": "value"
  }
}
```

```bash
hcloud AS UpdateGroupScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
