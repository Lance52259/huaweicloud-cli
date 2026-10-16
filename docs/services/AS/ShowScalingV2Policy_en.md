# ShowScalingV2Policy

This API is used to query details about a specified AS policy by policy ID.The difference between the V2 and V1 APIs for querying details of an AS policy is that V2 contains scaling resource types in response messages.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v2/{{project_id}}/scaling_policy/{{scaling_policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_policy_id
    required    string    path    Specifies the AS policy ID.
```

## Examples

```bash
hcloud AS ShowScalingV2Policy --cli-profile=profileName --project_id=value --scaling_policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  scaling_policy.scaling_policy_name
    string    Specifies the AS policy name.
  scaling_policy.scaling_policy_id
    string    Specifies the AS policy ID.
  scaling_policy.scaling_resource_id
    string    Specifies the scaling resource ID.
  scaling_policy.scaling_resource_type
    string    Specifies the scaling resource type.
    
    AS group: SCALING_GROUP
    Bandwidth: BANDWIDTH
  scaling_policy.policy_status
    string    Specifies the AS policy status.
    
    INSERVICE: The AS policy is enabled.
    PAUSED: The AS policy is disabled.
    EXECUTING: The AS policy is being executed.
  scaling_policy.scaling_policy_type
    string    Specifies the AS policy type.ALARM: indicates that the scaling action is triggered by an alarm. A value is returned for alarm_id, and no value is returned for scheduled_policy.SCHEDULED: indicates that the scaling action is triggered as scheduled. A value is returned for scheduled_policy, and no value is returned for alarm_id, recurrence_type, recurrence_value, start_time, or end_time.RECURRENCE: indicates that the scaling action is triggered periodically. Values are returned for scheduled_policy, recurrence_type, recurrence_value, start_time, and end_time, and no value is returned for alarm_id.
  scaling_policy.alarm_id
    string    Specifies the alarm ID.
  scaling_policy.scheduled_policy.launch_time
    string    Specifies the time when the scaling action is triggered. The time format complies with UTC.If scaling_policy_type is set to SCHEDULED, the time format is YYYY-MM-DDThh:mmZ.If scaling_policy_type is set to RECURRENCE, the time format is hh:mm.
  scaling_policy.scheduled_policy.recurrence_type
    string    Specifies the periodic triggering type. This parameter is mandatory when scaling_policy_type is set to RECURRENCE.Daily: indicates that the scaling action is triggered once a day.Weekly: indicates that the scaling action is triggered once a week.Monthly: indicates that the scaling action is triggered once a month.
  scaling_policy.scheduled_policy.recurrence_value
    string    Specifies the day when a periodic scaling action is triggered. This parameter is mandatory when scaling_policy_type is set to RECURRENCE.If recurrence_type is set to Daily, the value is null, indicating that the scaling action is triggered once a day.If recurrence_type is set to Weekly, the value ranges from 1 (Sunday) to 7 (Saturday). The digits refer to dates in each week and separated by a comma, such as 1,3,5.If recurrence_type is set to Monthly, the value ranges from 1 to 31. The digits refer to the dates in each month and separated by a comma, such as 1,10,13,28.NOTE:When recurrence_type is set to Daily, this parameter does not take effect.
  scaling_policy.scheduled_policy.start_time
    string    Specifies the start time of the scaling action triggered periodically. The time format complies with UTC. The default value is the local time.The time format is YYYY-MM-DDThh:mmZ.
  scaling_policy.scheduled_policy.end_time
    string    Specifies the end time of the scaling action triggered periodically. The time format complies with UTC. This parameter is mandatory when scaling_policy_type is set to RECURRENCE. When the scaling action is triggered periodically, the end time cannot be earlier than the current and start time.The time format is YYYY-MM-DDThh:mmZ.
  scaling_policy.scaling_policy_action.operation
    string    Specifies the operation to be performed. The default operation is ADD.If scaling_resource_type is set to SCALING_GROUP, the following operations are supported:ADD: indicates adding instances.REMOVE/REDUCE: indicates removing or reducing instances.SET: indicates setting the number of instances to a specified value.If scaling_resource_type is set to BANDWIDTH, the following operations are supported:ADD: indicates adding instances.REDUCE: indicates reducing instances.SET: indicates setting the number of instances to a specified value.
  scaling_policy.scaling_policy_action.size
    integer    Specifies the operation size. The value is an integer from 0 to 300. The default value is 1. This parameter can be set to 0 only when operation is set to SET.If scaling_resource_type is set to SCALING_GROUP, this parameter indicates the number of instances. The value is an integer from 0 to 300 and the default value is 1.If scaling_resource_type is set to BANDWIDTH, this parameter indicates the bandwidth (Mbit/s). The value is an integer from 1 to 300 and the default value is 1.If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set.
  scaling_policy.scaling_policy_action.percentage
    integer    Specifies the percentage of instances to be operated. If operation is set to ADD, REMOVE, or REDUCE, the value of this parameter is an integer from 1 to 20000. If operation is set to SET, the value is an integer from 0 to 20000.If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set. If neither size nor percentage is set, the default value of size is 1.If scaling_resource_type is set to BANDWIDTH, percentage is unavailable.
  scaling_policy.scaling_policy_action.limits
    integer    Specifies the operation restrictions.If scaling_resource_type is set to BANDWIDTH and operation is not SET, this parameter takes effect and the unit is Mbit/s.If operation is set to ADD, this parameter indicates the maximum bandwidth allowed.If operation is set to REDUCE, this parameter indicates the minimum bandwidth allowed.
  scaling_policy.interval_alarm_actions.[N].operation
    string    Specifies the operation to be performed. The default operation is ADD.
    If scaling_resource_type is set to SCALING_GROUP, the following operations are supported:
    ADD: indicates adding instances.
    REMOVE/REDUCE: indicates removing or reducing instances.
    SET: indicates setting the number of instances to a specified value.
    If scaling_resource_type is set to BANDWIDTH, the following operations are supported:
    ADD: indicates adding instances.
    REDUCE: indicates reducing instances.
    SET: indicates setting the number of instances to a specified value.
  scaling_policy.interval_alarm_actions.[N].limits
    integer    Specifies the operation restrictions.
    
    If scaling_resource_type is set to BANDWIDTH and operation is not SET, this parameter takes effect and the unit is Mbit/s.
    
    If operation is set to ADD, this parameter indicates the maximum bandwidth allowed.
    If operation is set to REDUCE, this parameter indicates the minimum bandwidth allowed.
  scaling_policy.interval_alarm_actions.[N].size
    integer    Specifies the operation size. The value is an integer from 0 to 300. The default value is 1. This parameter can be set to 0 only when operation is set to SET.
    
    If scaling_resource_type is set to SCALING_GROUP, this parameter indicates the number of instances. The value is an integer from 0 to 300 and the default value is 1.
    If scaling_resource_type is set to BANDWIDTH, this parameter indicates the bandwidth (Mbit/s). The value is an integer from 1 to 300 and the default value is 1.
    If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set.
  scaling_policy.interval_alarm_actions.[N].lower_bound
    number    -
  scaling_policy.interval_alarm_actions.[N].upper_bound
    number    -
  scaling_policy.interval_alarm_actions.[N].percentage
    integer    Specifies the percentage of instances to be operated. If operation is set to ADD, REMOVE, or REDUCE, the value of this parameter is an integer from 1 to 20000. If operation is set to SET, the value is an integer from 0 to 20000. If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set. If neither size nor percentage is set, the default value of size is 1. If scaling_resource_type is set to BANDWIDTH, percentage is unavailable.
  scaling_policy.cool_down_time
    integer    Specifies the cooldown period (s).
  scaling_policy.create_time
    string    Specifies the time when an AS policy was created. The time format complies with UTC.
  scaling_policy.meta_data.metadata_bandwidth_share_type
    string    Specifies the bandwidth sharing type in the bandwidth scaling policy.
  scaling_policy.meta_data.metadata_eip_id
    string    Specifies the EIP ID for the bandwidth in the bandwidth scaling policy.
  scaling_policy.meta_data.metadata_eip_address
    string    Specifies the EIP for the bandwidth in the bandwidth scaling policy.
  scaling_policy.description
    string    Specifies the AS policy description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "scaling_policy": {
    "alarm_id": "al1513822380493GvlJKZwA8",
    "cool_down_time": 900,
    "create_time": "2018-03-21T08:03:35Z",
    "meta_data": {
      "metadata_eip_address": "255.255.255.255",
      "metadata_eip_id": "263f0886-de6a-4e21-ad83-814ca9f3844e"
    },
    "policy_status": "INSERVICE",
    "scaling_policy_action": {
      "limits": 111,
      "operation": "ADD",
      "size": 1
    },
    "scaling_policy_id": "906f73ff-56e8-41b2-a005-8157d0c60361",
    "scaling_policy_name": "hth_aspolicy_1",
    "scaling_policy_type": "ALARM",
    "scaling_resource_id": "8ade64b5-d685-40b8-8582-4ce306ea37a6",
    "scaling_resource_type": "BANDWIDTH"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
