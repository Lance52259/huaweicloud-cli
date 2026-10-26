# ListAllScalingV2Policies

This API is used to query all AS policies for a tenant based on search criteria. The results are displayed by page.Search criteria can be the AS resource ID, AS resource type, AS policy name, AS policy ID, alarm ID, enterprise project ID, start line number, number of records, and sorting method.If no search criteria are specified, a maximum of 20 AS policies can be queried for a tenant by default.NOTE:The bandwidth scaling policy configured for a released EIP still occupies the quota of bandwidth scaling policy. The policy is only visible to the Huawei Cloud account and its IAM users with the global permissions.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v2/{{project_id}}/scaling_policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    optional    string    query    Specifies the alarm rule ID.
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project ID.If scaling_resource_type is set to SCALING_GROUP andall_granted_eps is transferred:When you use an account on Huawei Cloud or its IAM user with global permissions, this API will query scaling policies of the AS groups in all enterprise projects.When you use an IAM user with permissions to specific enterprise projects, this API will query scaling policies of the AS groups in these enterprise projects.NOTE:If the IAM user has permissions to more than 100 enterprise projects, this API will query only the AS policies of AS groups in the first 100 enterprise projects.If scaling_resource_type is set to BANDWIDTH andall_granted_eps is transferred:When you use an account on Huawei Cloud or its IAM user with global permissions, this API will query scaling policies of the bandwidths in all enterprise projects.When you use an IAM user with permissions to specific enterprise projects, this API will query the scaling policies of bandwidths in the enterprise projects specified by all_granted_eps. For details, see Querying Bandwidths in Elastic IP API Reference(https://support.huaweicloud.com/intl/en-us/api-eip/eip_apiBandwidth_0002.html).If scaling_resource_type is not specified andall_granted_eps is transferred:When you use an account on Huawei Cloud or its IAM user with global permissions, this API will query scaling policies of the AS groups and bandwidths in all enterprise projects.When you use an IAM user with permissions to specific enterprise projects, this API will query the scaling policies of AS groups and bandwidths in the enterprise projects.NOTE:If the IAM user has permissions to more than 100 enterprise projects, this API will only query the scaling policies of AS groups in the first 100 enterprise projects, as well as the scaling policies of bandwidths in the enterprise projects specified by all_granted_eps. For details, see Querying Bandwidths(https://support.huaweicloud.com/intl/en-us/api-eip/eip_apiBandwidth_0002.html).
  --limit
    optional    integer    query    Specifies the number of query records. The default value is 20. The value ranges from 0 to 100.
  --order
    optional    string    query    Specifies the sorting order.
    
    ASC: ascending order
    DESC: descending order
  --scaling_policy_id
    optional    string    query    Specifies the AS policy ID.
  --scaling_policy_name
    optional    string    query    Specifies the AS policy name.
  --scaling_policy_type
    optional    string    query    Specifies the AS policy type.
    
    ALARM: alarm policy
    SCHEDULED: scheduled policy
    RECURRENCE: periodic policy
  --scaling_resource_id
    optional    string    query    Specifies the scaling resource ID.
  --scaling_resource_type
    optional    string    query    Specifies the scaling resource type.
    
    AS group: SCALING_GROUP
    Bandwidth: BANDWIDTH
  --sort_by
    optional    string    query    Specifies the sorting method.POLICY_NAME: AS policies are sorted by name.TRIGGER_CONDITION: AS policies are sorted by trigger condition. For example, in ascending order, alarm policies are first, and others are sorted in ascending order based on the latest triggering time.CREATE_TIME: AS policies are sorted based on the creation time.
  --start_number
    optional    integer    query    Specifies the start line number. The default value is 0. The minimum parameter value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS ListAllScalingV2Policies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS ListAllScalingV2Policies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "order": "value",
    "scaling_policy_id": "value",
    "scaling_policy_name": "value",
    "scaling_policy_type": "value",
    "scaling_resource_id": "value",
    "scaling_resource_type": "value",
    "sort_by": "value",
    "start_number": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS ListAllScalingV2Policies --cli-profile=profileName --cli-jsonInput=request.json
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
  scaling_policies.[N].scaling_policy_name
    string    Specifies the AS policy name.
  scaling_policies.[N].scaling_policy_id
    string    Specifies the AS policy ID.
  scaling_policies.[N].scaling_resource_id
    string    Specifies the scaling resource ID.
  scaling_policies.[N].scaling_resource_type
    string    Specifies the scaling resource type.
    
    AS group: SCALING_GROUP
    Bandwidth: BANDWIDTH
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
    string    Specifies the operation to be performed. The default operation is ADD.If scaling_resource_type is set to SCALING_GROUP, the following operations are supported:ADD: indicates adding instances.REMOVE/REDUCE: indicates removing or reducing instances.SET: indicates setting the number of instances to a specified value.If scaling_resource_type is set to BANDWIDTH, the following operations are supported:ADD: indicates adding instances.REDUCE: indicates reducing instances.SET: indicates setting the number of instances to a specified value.
  scaling_policies.[N].scaling_policy_action.size
    integer    Specifies the operation size. The value is an integer from 0 to 300. The default value is 1. This parameter can be set to 0 only when operation is set to SET.If scaling_resource_type is set to SCALING_GROUP, this parameter indicates the number of instances. The value is an integer from 0 to 300 and the default value is 1.If scaling_resource_type is set to BANDWIDTH, this parameter indicates the bandwidth (Mbit/s). The value is an integer from 1 to 300 and the default value is 1.If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set.
  scaling_policies.[N].scaling_policy_action.percentage
    integer    Specifies the percentage of instances to be operated. If operation is set to ADD, REMOVE, or REDUCE, the value of this parameter is an integer from 1 to 20000. If operation is set to SET, the value is an integer from 0 to 20000.If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set. If neither size nor percentage is set, the default value of size is 1.If scaling_resource_type is set to BANDWIDTH, percentage is unavailable.
  scaling_policies.[N].scaling_policy_action.limits
    integer    Specifies the operation restrictions.If scaling_resource_type is set to BANDWIDTH and operation is not SET, this parameter takes effect and the unit is Mbit/s.If operation is set to ADD, this parameter indicates the maximum bandwidth allowed.If operation is set to REDUCE, this parameter indicates the minimum bandwidth allowed.
  scaling_policies.[N].interval_alarm_actions.[N].operation
    string    Specifies the operation to be performed. The default operation is ADD.
    If scaling_resource_type is set to SCALING_GROUP, the following operations are supported:
    ADD: indicates adding instances.
    REMOVE/REDUCE: indicates removing or reducing instances.
    SET: indicates setting the number of instances to a specified value.
    If scaling_resource_type is set to BANDWIDTH, the following operations are supported:
    ADD: indicates adding instances.
    REDUCE: indicates reducing instances.
    SET: indicates setting the number of instances to a specified value.
  scaling_policies.[N].interval_alarm_actions.[N].limits
    integer    Specifies the operation restrictions.
    
    If scaling_resource_type is set to BANDWIDTH and operation is not SET, this parameter takes effect and the unit is Mbit/s.
    
    If operation is set to ADD, this parameter indicates the maximum bandwidth allowed.
    If operation is set to REDUCE, this parameter indicates the minimum bandwidth allowed.
  scaling_policies.[N].interval_alarm_actions.[N].size
    integer    Specifies the operation size. The value is an integer from 0 to 300. The default value is 1. This parameter can be set to 0 only when operation is set to SET.
    
    If scaling_resource_type is set to SCALING_GROUP, this parameter indicates the number of instances. The value is an integer from 0 to 300 and the default value is 1.
    If scaling_resource_type is set to BANDWIDTH, this parameter indicates the bandwidth (Mbit/s). The value is an integer from 1 to 300 and the default value is 1.
    If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set.
  scaling_policies.[N].interval_alarm_actions.[N].lower_bound
    number    -
  scaling_policies.[N].interval_alarm_actions.[N].upper_bound
    number    -
  scaling_policies.[N].interval_alarm_actions.[N].percentage
    integer    Specifies the percentage of instances to be operated. If operation is set to ADD, REMOVE, or REDUCE, the value of this parameter is an integer from 1 to 20000. If operation is set to SET, the value is an integer from 0 to 20000. If scaling_resource_type is set to SCALING_GROUP, either size or percentage can be set. If neither size nor percentage is set, the default value of size is 1. If scaling_resource_type is set to BANDWIDTH, percentage is unavailable.
  scaling_policies.[N].cool_down_time
    integer    Specifies the cooldown period (s).
  scaling_policies.[N].create_time
    string    Specifies the time when an AS policy was created. The time format complies with UTC.
  scaling_policies.[N].meta_data.metadata_bandwidth_share_type
    string    Specifies the bandwidth sharing type in the bandwidth scaling policy.
  scaling_policies.[N].meta_data.metadata_eip_id
    string    Specifies the EIP ID for the bandwidth in the bandwidth scaling policy.
  scaling_policies.[N].meta_data.metadata_eip_address
    string    Specifies the EIP for the bandwidth in the bandwidth scaling policy.
  scaling_policies.[N].description
    string    Specifies the AS policy description.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 20,
  "scaling_policies": [
    {
      "cool_down_time": 900,
      "create_time": "2017-08-31T03:02:41Z",
      "policy_status": "INSERVICE",
      "scaling_policy_action": {
        "operation": "ADD",
        "size": 1
      },
      "scaling_policy_id": "803a35a5-38fb-4d27-a042-496c14bc1fb8",
      "scaling_policy_name": "as-policy-7a75",
      "scaling_policy_type": "RECURRENCE",
      "scaling_resource_id": "8ade64b5-d685-40b8-8582-4ce306ea37a6",
      "scaling_resource_type": "SCALING_GROUP",
      "scheduled_policy": {
        "end_time": "2017-09-01T03:08Z",
        "launch_time": "03:30",
        "recurrence_type": "Daily",
        "start_time": "2017-08-28T03:08Z"
      }
    }
  ],
  "start_number": 0,
  "total_number": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
