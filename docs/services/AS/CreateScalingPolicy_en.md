# CreateScalingPolicy

This API is used to create an AS policy.An AS policy defines whether to increase or decrease the number of instances in an AS group. If the number and the expected number of instances in an AS group are different due to the execution of the AS policy, AS automatically adjusts the number of instances to the expected.AS supports the following policies: alarm-triggered policy, periodic policy, and scheduled policy.In the execution of the AS policy, you can set the number of instances to be scaled or perform a scaling action according to a percentage specified in the AS policy.

- Service: AS (AS)
- API Version: v1
- Request: `POST /autoscaling-api/v1/{{project_id}}/scaling_policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    body    Specifies the AS group ID, which can be obtained using the API for querying AS groups.
  --scaling_policy_name
    required    string    body    Specifies the AS policy name. The name contains only letters, digits, underscores (_), and hyphens (-), and cannot exceed 64 characters.
  --scaling_policy_type
    required    string    body    Specifies the AS policy type.ALARM (corresponding to alarm_id): indicates that the scaling action is triggered by an alarm.SCHEDULED (corresponding to scheduled_policy): indicates that the scaling action is triggered as scheduled.RECURRENCE (corresponding to scheduled_policy): indicates that the scaling action is triggered periodically.
  --alarm_id
    optional    string    body    Specifies the alarm rule ID. This parameter is mandatory when scaling_policy_type is set to ALARM. After this parameter is specified, the value of scheduled_policy does not take effect.After you create an alarm policy, the system automatically adds an alarm triggering activity of the autoscaling type to the alarm_actions field in the alarm rule specified by the parameter value.You can obtain the parameter value by querying Cloud Eye alarm rules. For details, see Querying the Alarm Rule List in Cloud Eye API Reference.
  --cool_down_time
    optional    integer    body    Specifies the cooldown period (in seconds). The value ranges from 0 to 86400 and is 300 by default.
  --scaling_policy_action.instance_number
    optional    integer    body    Specifies the number of instances to be operated. The default number is 1. The value range is as follows for a default quota:If operation is set to SET, the value ranges from 0 to 300.If operation is set to ADD, REMOVE, or REDUCE, the value ranges from 1 to 300.NOTE:Either instance_number or instance_percentage is required.
  --scaling_policy_action.instance_percentage
    optional    integer    body    Specifies the percentage of instances to be operated. You can increase, decrease, or set the number of instances in an AS group to the specified percentage of the current number of instances. If operation is set to ADD, REMOVE or REDUCE, the value is an integer from 1 to 20000. If operation is set to SET, the value is an integer from 0 to 20000.If neither instance_number nor instance_percentage is specified, the number of instances to be operated is 1.Either instance_number or instance_percentage is required.
  --scaling_policy_action.operation
    optional    string    body    Specifies the operation to be performed. The default operation is ADD.ADD: adds specified number of instances to the AS group.REMOVE/REDUCE: removes or reduces specified number of instances from the AS group.SET: sets the number of instances in the AS group.
  --scheduled_policy.end_time
    optional    string    body    Specifies the end time of the scaling action triggered periodically. The time format complies with UTC. This parameter is mandatory when scaling_policy_type is set to RECURRENCE. When the scaling action is triggered periodically, the end time cannot be earlier than the current and start time.The time format is YYYY-MM-DDThh:mmZ.
  --scheduled_policy.launch_time
    optional    string    body    Specifies the time when the scaling action is triggered. The time format complies with UTC.If scaling_policy_type is set to SCHEDULED, the time format is YYYY-MM-DDThh:mmZ.If scaling_policy_type is set to RECURRENCE, the time format is hh:mm.
  --scheduled_policy.recurrence_type
    optional    string    body    Specifies the periodic triggering type. This parameter is mandatory when scaling_policy_type is set to RECURRENCE.Daily: indicates that the scaling action is triggered once a day.Weekly: indicates that the scaling action is triggered once a week.Monthly: indicates that the scaling action is triggered once a month.
  --scheduled_policy.recurrence_value
    optional    string    body    Specifies the day when a periodic scaling action is triggered. This parameter is mandatory when scaling_policy_type is set to RECURRENCE.If recurrence_type is set to Daily, the value is null, indicating that the scaling action is triggered once a day.If recurrence_type is set to Weekly, the value ranges from 1 (Sunday) to 7 (Saturday). The digits refer to dates in each week and separated by a comma, such as 1,3,5.If recurrence_type is set to Monthly, the value ranges from 1 to 31. The digits refer to the dates in each month and separated by a comma, such as 1,10,13,28.NOTE:When recurrence_type is set to Daily, this parameter does not take effect.
  --scheduled_policy.start_time
    optional    string    body    Specifies the start time of the scaling action triggered periodically. The time format complies with UTC. The default value is the local time.The time format is YYYY-MM-DDThh:mmZ.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS CreateScalingPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS CreateScalingPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_id": "string",
    "cool_down_time": 0,
    "scaling_group_id": "string",
    "scaling_policy_action": {
      "instance_number": 1,
      "instance_percentage": 0,
      "operation": "ADD"
    },
    "scaling_policy_name": "string",
    "scaling_policy_type": "ALARM",
    "scheduled_policy": {
      "end_time": "string",
      "launch_time": "string",
      "recurrence_type": "Daily",
      "recurrence_value": "string",
      "start_time": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS CreateScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  scaling_policy_id
    string    Specifies the AS policy ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scaling_policy_id": "0h327883-324n-4dzd-9c61-68d03ee191dd"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
