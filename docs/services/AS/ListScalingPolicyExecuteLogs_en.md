# ListScalingPolicyExecuteLogs

This API is used to query the historical records of AS policy execution based on search criteria. The results are displayed by page.Search criteria can be the log ID, AS resource type, AS resource ID, policy execution type, start time, end time, start line number, and number of records.If no search criteria are specified, a maximum of 20 AS policy execution logs can be queried by default.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v1/{{project_id}}/scaling_policy_execute_log/{{scaling_policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_policy_id
    required    string    path    Specifies the AS policy ID.
  --end_time
    optional    string    query    Specifies the end time that complies with UTC for querying AS policy execution logs. The format of the end time is yyyy-MM-ddThh:mm:ssZ.
  --execute_type
    optional    string    query    Specifies the AS policy execution type.
    
    SCHEDULED: automatically triggered at a specified time point
    RECURRENCE: automatically triggered at a specified time period
    ALARM: alarm-triggered
    MANUAL: manually triggered
    INTERVAL_ALARM: automatically triggered by a refined scaling policy
  --limit
    optional    integer    query    Specifies the number of query records. The default value is 20. The value range is 0 to 100.
  --log_id
    optional    string    query    Specifies the ID of an AS policy execution log.
  --scaling_resource_id
    optional    string    query    Specifies the scaling resource ID.
  --scaling_resource_type
    optional    string    query    Specifies the scaling resource type.
    
    AS group: SCALING_GROUP
    Bandwidth: BANDWIDTH
  --start_number
    optional    integer    query    Specifies the start line number. The default value is 0. The minimum parameter value is 0.
  --start_time
    optional    string    query    Specifies the start time that complies with UTC for querying AS policy execution logs. The format of the start time is yyyy-MM-ddThh:mm:ssZ.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS ListScalingPolicyExecuteLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS ListScalingPolicyExecuteLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "scaling_policy_id": "value"
  },
  "query": {
    "end_time": "value",
    "execute_type": "value",
    "limit": 1,
    "log_id": "value",
    "scaling_resource_id": "value",
    "scaling_resource_type": "value",
    "start_number": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS ListScalingPolicyExecuteLogs --cli-profile=profileName --cli-jsonInput=request.json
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
  scaling_policy_execute_log.[N].status
    string    Specifies the AS policy execution status.
    
    SUCCESS: The AS policy has been executed.
    FAIL: Executing the AS policy failed.
    EXECUTING: The AS policy is being executed.
  scaling_policy_execute_log.[N].failed_reason
    string    Specifies the AS policy execution failure.
  scaling_policy_execute_log.[N].execute_type
    string    Specifies the AS policy execution type.
    
    SCHEDULED: automatically triggered at a specified time point
    RECURRENCE: automatically triggered at a specified time period
    ALARM: alarm-triggered
    MANUAL: manually triggered
    INTERVAL_ALARM: automatically triggered by a refined scaling policy
  scaling_policy_execute_log.[N].execute_time
    string    Specifies the time when an AS policy was executed. The time format complies with UTC.
  scaling_policy_execute_log.[N].id
    string    Specifies the ID of an AS policy execution log.
  scaling_policy_execute_log.[N].tenant_id
    string    Specifies the project ID.
  scaling_policy_execute_log.[N].scaling_policy_id
    string    Specifies the AS policy ID.
  scaling_policy_execute_log.[N].scaling_resource_type
    string    Specifies the scaling resource type.
    
    AS group: SCALING_GROUP
    Bandwidth: BANDWIDTH
  scaling_policy_execute_log.[N].scaling_resource_id
    string    Specifies the scaling resource ID.
  scaling_policy_execute_log.[N].old_value
    string    Specifies the source value.
  scaling_policy_execute_log.[N].desire_value
    string    Specifies the target value.
  scaling_policy_execute_log.[N].limit_value
    string    Specifies the operation restrictions.If scaling_resource_type is set to BANDWIDTH and operation is not SET, this parameter takes effect and the unit is Mbit/s.In this case:If operation is set to ADD, this parameter indicates the maximum bandwidth allowed.If operation is set to REDUCE, this parameter indicates the minimum bandwidth allowed.
  scaling_policy_execute_log.[N].type
    string    Specifies the AS policy execution type.
    
    ADD: indicates adding instances.
    REMOVE: indicates reducing instances.
    SET: indicates setting the number of instances to a specified value.
  scaling_policy_execute_log.[N].job_records.[N].job_name
    string    Specifies the task name.
  scaling_policy_execute_log.[N].job_records.[N].record_type
    string    Specifies the record type.
    
    API: API calling type
    MEG: message type
  scaling_policy_execute_log.[N].job_records.[N].record_time
    string    Specifies the record time.
  scaling_policy_execute_log.[N].job_records.[N].request
    string    Specifies the request body. This parameter is valid only if record_type is set to API.
  scaling_policy_execute_log.[N].job_records.[N].response
    string    Specifies the response body. This parameter is valid only if record_type is set to API.
  scaling_policy_execute_log.[N].job_records.[N].code
    string    Specifies the returned code. This parameter is valid only if record_type is set to API.
  scaling_policy_execute_log.[N].job_records.[N].message
    string    Specifies the message. This parameter is valid only if record_type is set to MEG.
  scaling_policy_execute_log.[N].job_records.[N].job_status
    string    Specifies the execution status of the task.
    
    SUCCESS: The task is successfully executed.
    FAIL: The task failed to be executed.
  scaling_policy_execute_log.[N].meta_data.metadata_bandwidth_share_type
    string    Specifies the bandwidth sharing type in the bandwidth scaling policy.
  scaling_policy_execute_log.[N].meta_data.metadata_eip_id
    string    Specifies the EIP ID for the bandwidth in the bandwidth scaling policy.
  scaling_policy_execute_log.[N].meta_data.metadataeip_address
    string    Specifies the EIP for the bandwidth in the bandwidth scaling policy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "scaling_policy_execute_log": [
    {
      "desire_value": "string",
      "execute_time": "string",
      "execute_type": "SCHEDULE",
      "failed_reason": "string",
      "id": "string",
      "job_records": [
        {
          "code": "string",
          "job_name": "string",
          "job_status": "SUCCESS",
          "message": "string",
          "record_time": "string",
          "record_type": "API",
          "request": "string",
          "response": "string"
        }
      ],
      "limit_value": "string",
      "meta_data": {
        "metadata_bandwidth_share_type": "string",
        "metadata_eip_id": "string",
        "metadataeip_address": "string"
      },
      "old_value": "string",
      "scaling_policy_id": "string",
      "scaling_resource_id": "string",
      "scaling_resource_type": "SCALING_GROUP",
      "status": "SUCCESS",
      "tenant_id": "string",
      "type": "ADD"
    }
  ],
  "start_number": 0,
  "total_number": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
