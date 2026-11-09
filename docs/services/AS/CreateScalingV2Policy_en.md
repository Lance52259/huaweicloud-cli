# CreateScalingV2Policy

This API is used to create an AS policy for an AS group or bandwidth.The difference between the V2 and V1 APIs for creating an AS policy is that V2 supports creating an AS policy for adjusting bandwidth and differentiating scaling resources by their types.

- Service: AS (AS)
- API Version: v1
- Request: `POST /autoscaling-api/v2/{{project_id}}/scaling_policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_policy_name
    required    string    body    Specifies the AS policy name. The name contains only letters, digits, underscores (_), and hyphens (-), and cannot exceed 64 characters.
  --scaling_policy_type
    required    string    body    Specifies the AS policy type.ALARM (corresponding to alarm_id): indicates that the scaling action is triggered by an alarm.SCHEDULED (corresponding to scheduled_policy): indicates that the scaling action is triggered as scheduled.RECURRENCE (corresponding to scheduled_policy): indicates that the scaling action is triggered periodically.INTERVAL_ALARM (corresponding to alarm_id): indicates that the scaling action is triggered by a refined scaling policy.
  --scaling_resource_id
    required    string    body    Specifies the scaling resource ID, which is the unique ID of an AS group or bandwidth.If scaling_resource_type is set to SCALING_GROUP, this parameter indicates the unique AS group ID.If scaling_resource_type is set to BANDWIDTH, this parameter indicates the unique bandwidth ID.NOTE:AS cannot scale yearly/monthly bandwidths.
  --scaling_resource_type
    required    string    body    Specifies the scaling resource type.
    
    AS group: SCALING_GROUP
    Bandwidth: BANDWIDTH
  --alarm_id
    optional    string    body    Specifies the alarm rule ID. This parameter is mandatory when scaling_policy_type is set to ALARM. After this parameter is specified, the value of scheduled_policy does not take effect.After you create an alarm policy, the system automatically adds an alarm triggering activity of the autoscaling type to the alarm_actions field in the alarm rule specified by the parameter value.You can obtain the parameter value by querying Cloud Eye alarm rules. For details, see Querying the Alarm Rule List in Cloud Eye API Reference.
  --cool_down_time
    optional    integer    body    Specifies the cooldown period (in seconds). The value ranges from 0 to 86400 and is 300 by default.
  --description
    optional    string    body    Specifies the description of the AS policy. The value can contain 1 to 256 characters.
  --interval_alarm_actions.[N].limits
    optional    integer    body    Specifies the operation restrictions.
    
    If scaling_resource_type is set to BANDWIDTH and operation is not SET, this parameter takes effect and the unit is Mbit/s.
    
    If operation is set to ADD, this parameter indicates the maximum bandwidth allowed.
    If operation is set to REDUCE, this parameter indicates the minimum bandwidth allowed.
  --interval_alarm_actions.[N].lower_bound
    optional    number    body    -
  --interval_alarm_actions.[N].operation
    optional    string    body    Specifies the operation to be performed. The default operation is ADD.
    If scaling_resource_type is set to SCALING_GROUP, the following operations are supported:
    ADD: indicates adding instances.
    REMOVE/REDUCE: indicates removing or reducing instances.
    SET: indicates setting the number of instances to a specified value.
    If scaling_resource_type is set to BANDWIDTH, the following operations are supported:
    ADD: indicates adding instances.
    REDUCE: indicates reducing instances.
    SET: indicates setting the number of instances to a specified value.
  --interval_alarm_actions.[N].percentage
    optional    integer    body    Specifies the percentage of instances to be operated. If operation is set to ADD, REMOVE, or REDUCE, the value of this parameter is an integer from 1 to 20000. If operation is set to SET, the value is an integer from 0 to 20000. If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set. If neither size nor percentage is set, the default value of size is 1. If scaling_resource_type is set to BANDWIDTH, percentage is unavailable.
  --interval_alarm_actions.[N].size
    optional    integer    body    Specifies the operation size. The value is an integer from 0 to 300. The default value is 1. This parameter can be set to 0 only when operation is set to SET.
    
    If scaling_resource_type is set to SCALING_GROUP, this parameter indicates the number of instances. The value is an integer from 0 to 300 and the default value is 1.
    If scaling_resource_type is set to BANDWIDTH, this parameter indicates the bandwidth (Mbit/s). The value is an integer from 1 to 300 and the default value is 1.
    If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set.
  --interval_alarm_actions.[N].upper_bound
    optional    number    body    -
  --scaling_policy_action.limits
    optional    integer    body    Specifies the operation restrictions.If scaling_resource_type is set to BANDWIDTH and operation is not SET, this parameter takes effect and the unit is Mbit/s.If operation is set to ADD, this parameter indicates the maximum bandwidth allowed.If operation is set to REDUCE, this parameter indicates the minimum bandwidth allowed.
  --scaling_policy_action.operation
    optional    string    body    Specifies the operation to be performed. The default operation is ADD.If scaling_resource_type is set to SCALING_GROUP, the following operations are supported:ADD: indicates adding instances.REMOVE/REDUCE: indicates removing or reducing instances.SET: indicates setting the number of instances to a specified value.If scaling_resource_type is set to BANDWIDTH, the following operations are supported:ADD: indicates adding instances.REDUCE: indicates reducing instances.SET: indicates setting the number of instances to a specified value.
  --scaling_policy_action.percentage
    optional    integer    body    Specifies the percentage of instances to be operated. If operation is set to ADD, REMOVE, or REDUCE, the value of this parameter is an integer from 1 to 20000. If operation is set to SET, the value is an integer from 0 to 20000.If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set. If neither size nor percentage is set, the default value of size is 1.If scaling_resource_type is set to BANDWIDTH, percentage is unavailable.
  --scaling_policy_action.size
    optional    integer    body    Specifies the operation size. The value is an integer from 0 to 300. The default value is 1. This parameter can be set to 0 only when operation is set to SET.If scaling_resource_type is set to SCALING_GROUP, this parameter indicates the number of instances. The value is an integer from 0 to 300 and the default value is 1.If scaling_resource_type is set to BANDWIDTH, this parameter indicates the bandwidth (Mbit/s). The value is an integer from 1 to 300 and the default value is 1.If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set.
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

Run `hcloud AS CreateScalingV2Policy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS CreateScalingV2Policy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_id": "al1513822380493GvlJKZwA8",
    "cool_down_time": 900,
    "description": "string",
    "interval_alarm_actions": [
      {
        "limits": 10,
        "lower_bound": 0,
        "operation": "ADD",
        "percentage": 0,
        "size": 1,
        "upper_bound": 0
      }
    ],
    "scaling_policy_action": {
      "limits": 10,
      "operation": "ADD",
      "percentage": 0,
      "size": 1
    },
    "scaling_policy_name": "hth_aspolicy_1",
    "scaling_policy_type": "ALARM",
    "scaling_resource_id": "8ade64b5-d685-40b8-8582-4ce306ea37a6",
    "scaling_resource_type": "BANDWIDTH",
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
hcloud AS CreateScalingV2Policy --cli-profile=profileName --cli-jsonInput=request.json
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
