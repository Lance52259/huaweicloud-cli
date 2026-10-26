# ListScalingPolicies

This API is used to query AS policies based on search criteria. The results are displayed by page.Search criteria can be the AS policy name, policy type, policy ID, start line number, and number of records.If no search criteria are specified, a maximum of 20 AS policies for a specified AS group can be queried for a tenant by default.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling_policy/{{scaling_group_id}}/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --limit
    optional    integer    query    Specifies the number of query records. The default value is 20. The value ranges from 0 to 100.
  --scaling_policy_id
    optional    string    query    Specifies the AS policy ID.
  --scaling_policy_name
    optional    string    query    Specifies the AS policy name.
  --scaling_policy_type
    optional    string    query    Specifies the AS policy type.
    
    ALARM: alarm policy
    SCHEDULED: scheduled policy
    RECURRENCE: periodic policy
  --start_number
    optional    integer    query    Specifies the start line number. The default value is 0. The minimum parameter value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS ListScalingPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS ListScalingPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "scaling_group_id": "value"
  },
  "query": {
    "limit": 1,
    "scaling_policy_id": "value",
    "scaling_policy_name": "value",
    "scaling_policy_type": "value",
    "start_number": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS ListScalingPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_number
    integer    Specifies the total number of query records.
  start_number
    integer    Specifies the start line number.
  limit
    integer    Specifies the maximum number of resources to be queried.
  scaling_policies.[N].scaling_group_id
    string    Specifies the AS group ID.
  scaling_policies.[N].scaling_policy_name
    string    Specifies the AS policy name.
  scaling_policies.[N].scaling_policy_id
    string    Specifies the AS policy ID.
  scaling_policies.[N].policy_status
    string    Specifies the AS policy status.
    
    INSERVICE: The AS policy is enabled.
    PAUSED: The AS policy is disabled.
    EXECUTING: The AS policy is being executed.
  scaling_policies.[N].scaling_policy_type
    string    Specifies the AS policy type.ALARM: indicates that the scaling action is triggered by an alarm. A value is returned for alarm_id, and no value is returned for scheduled_policy.SCHEDULED: indicates that the scaling action is triggered as scheduled. A value is returned for scheduled_policy, and no value is returned for alarm_id, recurrence_type, recurrence_value, start_time, or end_time.RECURRENCE: indicates that the scaling action is triggered periodically. Values are returned for scheduled_policy, recurrence_type, recurrence_value, start_time, and end_time, and no value is returned for alarm_id.
  scaling_policies.[N].alarm_id
    string    Specifies the alarm ID.
  scaling_policies.[N].scheduled_policy.launch_time
    string    Specifies the time when the scaling action is triggered. The time format complies with UTC.If scaling_policy_type is set to SCHEDULED, the time format is YYYY-MM-DDThh:mmZ.If scaling_policy_type is set to RECURRENCE, the time format is hh:mm.
  scaling_policies.[N].scheduled_policy.recurrence_type
    string    Specifies the periodic triggering type. This parameter is mandatory when scaling_policy_type is set to RECURRENCE.Daily: indicates that the scaling action is triggered once a day.Weekly: indicates that the scaling action is triggered once a week.Monthly: indicates that the scaling action is triggered once a month.
  scaling_policies.[N].scheduled_policy.recurrence_value
    string    Specifies the day when a periodic scaling action is triggered. This parameter is mandatory when scaling_policy_type is set to RECURRENCE.If recurrence_type is set to Daily, the value is null, indicating that the scaling action is triggered once a day.If recurrence_type is set to Weekly, the value ranges from 1 (Sunday) to 7 (Saturday). The digits refer to dates in each week and separated by a comma, such as 1,3,5.If recurrence_type is set to Monthly, the value ranges from 1 to 31. The digits refer to the dates in each month and separated by a comma, such as 1,10,13,28.NOTE:When recurrence_type is set to Daily, this parameter does not take effect.
  scaling_policies.[N].scheduled_policy.start_time
    string    Specifies the start time of the scaling action triggered periodically. The time format complies with UTC. The default value is the local time.The time format is YYYY-MM-DDThh:mmZ.
  scaling_policies.[N].scheduled_policy.end_time
    string    Specifies the end time of the scaling action triggered periodically. The time format complies with UTC. This parameter is mandatory when scaling_policy_type is set to RECURRENCE. When the scaling action is triggered periodically, the end time cannot be earlier than the current and start time.The time format is YYYY-MM-DDThh:mmZ.
  scaling_policies.[N].scaling_policy_action.operation
    string    Specifies the operation to be performed. The default operation is ADD.ADD: adds specified number of instances to the AS group.REMOVE/REDUCE: removes or reduces specified number of instances from the AS group.SET: sets the number of instances in the AS group.
  scaling_policies.[N].scaling_policy_action.instance_number
    integer    Specifies the number of instances to be operated. The default number is 1. The value range is as follows for a default quota:If operation is set to SET, the value ranges from 0 to 300.If operation is set to ADD, REMOVE, or REDUCE, the value ranges from 1 to 300.NOTE:Either instance_number or instance_percentage is required.
  scaling_policies.[N].scaling_policy_action.instance_percentage
    integer    Specifies the percentage of instances to be operated. You can increase, decrease, or set the number of instances in an AS group to the specified percentage of the current number of instances. If operation is set to ADD, REMOVE or REDUCE, the value is an integer from 1 to 20000. If operation is set to SET, the value is an integer from 0 to 20000.If neither instance_number nor instance_percentage is specified, the number of instances to be operated is 1.Either instance_number or instance_percentage is required.
  scaling_policies.[N].cool_down_time
    integer    Specifies the cooldown period (s).
  scaling_policies.[N].create_time
    string    Specifies the time when an AS policy was created. The time format complies with UTC.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 20,
  "scaling_policies": [
    {
      "cool_down_time": 300,
      "create_time": "2015-07-24T01:09:30Z",
      "policy_status": "INSERVICE",
      "scaling_group_id": "e5d27f5c-dd76-4a61-b4bc-a67c5686719a",
      "scaling_policy_action": {
        "instance_number": 1,
        "operation": "REMOVE"
      },
      "scaling_policy_id": "fd7d63ce-8f5c-443e-b9a0-bef9386b23b3",
      "scaling_policy_name": "as-policy-test",
      "scaling_policy_type": "SCHEDULED",
      "scheduled_policy": {
        "launch_time": "2015-07-24T01:21Z"
      }
    }
  ],
  "start_number": 0,
  "total_number": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
