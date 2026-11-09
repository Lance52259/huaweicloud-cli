# CreateGroupScheduledTask

'This API is used to create an AS scheduled task. An AS scheduled task defines scheduled policy and corresponding  action for an AS Group. Tasks are triggered automatically to  perform action that adjusts max instance number and min instance  number of AS group. Currently, AS scheduled task supports the  following policies: periodic policy and point-in-time policy.'

- Service: AS (AS)
- API Version: v1
- Request: `POST /autoscaling-api/v1/{{project_id}}/scaling-groups/{{scaling_group_id}}/scheduled-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --name
    required    string    body    Specifies the AS scheduled task name. The name contains only letters, digits, underscores (_), and hyphens (-), and cannot exceed 64 characters.
  --scheduled_policy.launch_time
    required    string    body    Specifies the time when the scaling action is triggered. The time format complies with UTC. If recurrence_type is empty or null, the time format is yyyy-MM-ddTHH:mmZ. If recurrence_type is not empty, the time format is HH:mm.
  --instance_number.desire
    optional    integer    body    -
  --instance_number.max
    optional    integer    body    Specifies the maximum of instances for AS group. NOTE: At least one of the max and min is required.  If both max and min are specified, the min value  should be less than or equal to the max value.
  --instance_number.min
    optional    integer    body    Specifies the minimum of instances for AS group. NOTE: At least one of the max and min is required.  If both max and min are specified, the min value  should be less than or equal to the max value.
  --scheduled_policy.end_time
    optional    string    body    Specifies the end time of the scaling action triggered periodically. The time format complies with UTC.  When the scaling action is triggered periodically, the end time cannot be earlier than the current and start time. The time format is yyyy-MM-ddTHH:mmZ.
  --scheduled_policy.recurrence_type
    optional    string    body    'Specifies the periodic triggering type. DAILY: indicates that the scaling action is triggered once a day. WEEKLY: indicates that the scaling action is triggered once a week. MONTHLY: indicates that the scaling action is triggered once a month.'
  --scheduled_policy.recurrence_value
    optional    string    body    Specifies the day when a periodic scaling action is triggered. If recurrence_type is set to DAILY, the value is null, indicating that the scaling action is triggered once a day. If recurrence_type is set to WEEKLY, the value ranges from 1 (Sunday) to 7 (Saturday). The digits refer to dates in each week and separated by a comma, such as 1,3,5. If recurrence_type is set to MONTHLY, the value ranges from 1 to 31. The digits refer to the dates in each month and separated by a comma, such as 1,10,13,28.
  --scheduled_policy.start_time
    optional    string    body    Specifies the start time of the scaling action triggered periodically. The time format complies with UTC. The default value is the local time. The time format is yyyy-MM-ddTHH:mmZ.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS CreateGroupScheduledTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS CreateGroupScheduledTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "instance_number": {
      "desire": 0,
      "max": 1,
      "min": 1
    },
    "name": "string",
    "scheduled_policy": {
      "end_time": "string",
      "launch_time": "string",
      "recurrence_type": "DAILY",
      "recurrence_value": "string",
      "start_time": "string"
    }
  },
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS CreateGroupScheduledTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    the AS scheduled task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "0h327883-324n-4dzd-9c61-68d03ee191dd"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
