# ListScalingActivityV2Logs

This API is used to query scaling action logs based on search criteria. The scaling actions include increasing instances, setting instances to the standby mode, and migrating instances to balance load. The results are displayed by page.The difference between the V2 and V1 APIs for querying scaling action logs is that V2 displays more detailed action logs, such as ELB migration logs and instance standby logs.Search criteria can be the start time, end time, start line number, number of records, and scaling action type.If no search criteria are specified, a maximum of 20 scaling action logs can be queried by default.

- Service: AS (AS)
- API Version: v1
- Request: `GET /autoscaling-api/v2/{{project_id}}/scaling_activity_log/{{scaling_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --scaling_group_id
    required    string    path    Specifies the AS group ID.
  --end_time
    optional    string    query    Specifies the end time that complies with UTC for querying scaling action logs. The format of the end time is yyyy-MM-ddThh:mm:ssZ.
  --limit
    optional    integer    query    Specifies the number of query records. The default value is 20. The value ranges from 0 to 100.
  --log_id
    optional    string    query    Specifies the scaling action log ID.
  --start_number
    optional    integer    query    Specifies the start line number. The default value is 0. The minimum parameter value is 0.
  --start_time
    optional    string    query    Specifies the start time that complies with UTC for querying scaling action logs. The format of the start time is yyyy-MM-ddThh:mm:ssZ.
  --status
    optional    string    query    Specifies the status of the scaling action.
    
    SUCCESS: The scaling action has been performed.
    FAIL: Performing the scaling action failed.
    DOING: The scaling action is being performed.
  --type
    optional    string    query    Specifies the types of the scaling actions to be queried. Different types are separated by commas (,).NORMAL: indicates a common scaling action.MANUAL_REMOVE: indicates manually removing instances from an AS group.MANUAL_DELETE: indicates manually removing and deleting instances from an AS group.MANUAL_ADD: indicates manually adding instances to an AS group.ELB_CHECK_DELETE: indicates that instances are removed from an AS group and deleted based on the ELB health check result.AUDIT_CHECK_DELETE: indicates that instances are removed from an AS group and deleted based on the OpenStack audit.DIFF: indicates that the number of expected instances is different from the actual number of instances.MODIFY_ELB: indicates the load balancer migration.ENTER_STANDBY: indicates setting instances to standby mode.EXIT_STANDBY: indicates canceling standby mode for instances.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AS ListScalingActivityV2Logs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AS ListScalingActivityV2Logs --skeleton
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
    "end_time": "value",
    "limit": 1,
    "log_id": "value",
    "start_number": 1,
    "start_time": "value",
    "status": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AS ListScalingActivityV2Logs --cli-profile=profileName --cli-jsonInput=request.json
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
    integer    pecifies the maximum number of resources to be queried.
  scaling_activity_log.[N].status
    string    Specifies the status of the scaling action.
    
    SUCCESS: The scaling action has been performed.
    FAIL: Performing the scaling action failed.
    DOING: The scaling action is being performed.
  scaling_activity_log.[N].start_time
    string    Specifies the start time of the scaling action. The time format must comply with UTC.
  scaling_activity_log.[N].end_time
    string    Specifies the end time of the scaling action. The time format must comply with UTC.
  scaling_activity_log.[N].id
    string    Specifies the scaling action log ID.
  scaling_activity_log.[N].instance_removed_list.[N].instance_name
    string    Specifies the ECS name.
  scaling_activity_log.[N].instance_removed_list.[N].instance_id
    string    Specifies the ECS ID.
  scaling_activity_log.[N].instance_removed_list.[N].failed_reason
    string    Specifies the cause of the instance scaling failure.
  scaling_activity_log.[N].instance_removed_list.[N].failed_details
    string    Specifies details of the instance scaling failure.
  scaling_activity_log.[N].instance_removed_list.[N].instance_config
    string    Specifies the information about instance configurations.
  scaling_activity_log.[N].instance_deleted_list.[N].instance_name
    string    Specifies the ECS name.
  scaling_activity_log.[N].instance_deleted_list.[N].instance_id
    string    Specifies the ECS ID.
  scaling_activity_log.[N].instance_deleted_list.[N].failed_reason
    string    Specifies the cause of the instance scaling failure.
  scaling_activity_log.[N].instance_deleted_list.[N].failed_details
    string    Specifies details of the instance scaling failure.
  scaling_activity_log.[N].instance_deleted_list.[N].instance_config
    string    Specifies the information about instance configurations.
  scaling_activity_log.[N].instance_added_list.[N].instance_name
    string    Specifies the ECS name.
  scaling_activity_log.[N].instance_added_list.[N].instance_id
    string    Specifies the ECS ID.
  scaling_activity_log.[N].instance_added_list.[N].failed_reason
    string    Specifies the cause of the instance scaling failure.
  scaling_activity_log.[N].instance_added_list.[N].failed_details
    string    Specifies details of the instance scaling failure.
  scaling_activity_log.[N].instance_added_list.[N].instance_config
    string    Specifies the information about instance configurations.
  scaling_activity_log.[N].instance_failed_list.[N].instance_name
    string    Specifies the ECS name.
  scaling_activity_log.[N].instance_failed_list.[N].instance_id
    string    Specifies the ECS ID.
  scaling_activity_log.[N].instance_failed_list.[N].failed_reason
    string    Specifies the cause of the instance scaling failure.
  scaling_activity_log.[N].instance_failed_list.[N].failed_details
    string    Specifies details of the instance scaling failure.
  scaling_activity_log.[N].instance_failed_list.[N].instance_config
    string    Specifies the information about instance configurations.
  scaling_activity_log.[N].instance_standby_list.[N].instance_name
    string    Specifies the ECS name.
  scaling_activity_log.[N].instance_standby_list.[N].instance_id
    string    Specifies the ECS ID.
  scaling_activity_log.[N].instance_standby_list.[N].failed_reason
    string    Specifies the cause of the instance scaling failure.
  scaling_activity_log.[N].instance_standby_list.[N].failed_details
    string    Specifies details of the instance scaling failure.
  scaling_activity_log.[N].instance_standby_list.[N].instance_config
    string    Specifies the information about instance configurations.
  scaling_activity_log.[N].scaling_value
    integer    Specifies the number of added or deleted instances during the scaling.
  scaling_activity_log.[N].description
    string    Specifies the description of the scaling action.
  scaling_activity_log.[N].instance_value
    integer    Specifies the number of instances in the AS group.
  scaling_activity_log.[N].desire_value
    integer    Specifies the expected number of instances for the scaling action.
  scaling_activity_log.[N].lb_bind_success_list.[N].lbaas_listener.listener_id
    string    Specifies the listener ID.
  scaling_activity_log.[N].lb_bind_success_list.[N].lbaas_listener.pool_id
    string    Specifies the backend ECS group ID.
  scaling_activity_log.[N].lb_bind_success_list.[N].lbaas_listener.protocol_port
    integer    Specifies the backend protocol port, which is the port on which a backend ECS listens for traffic.
  scaling_activity_log.[N].lb_bind_success_list.[N].lbaas_listener.weight
    integer    Specifies the weight, which determines the portion of requests a backend ECS processes when being compared to other backend ECSs added to the same listener.
  scaling_activity_log.[N].lb_bind_success_list.[N].listener
    string    Specifies information about a classic load balancer.
  scaling_activity_log.[N].lb_bind_success_list.[N].failed_reason
    string    Specifies the cause of a load balancer migration failure.
  scaling_activity_log.[N].lb_bind_success_list.[N].failed_details
    string    Specifies the details of a load balancer migration failure.
  scaling_activity_log.[N].lb_bind_failed_list.[N].lbaas_listener.listener_id
    string    Specifies the listener ID.
  scaling_activity_log.[N].lb_bind_failed_list.[N].lbaas_listener.pool_id
    string    Specifies the backend ECS group ID.
  scaling_activity_log.[N].lb_bind_failed_list.[N].lbaas_listener.protocol_port
    integer    Specifies the backend protocol port, which is the port on which a backend ECS listens for traffic.
  scaling_activity_log.[N].lb_bind_failed_list.[N].lbaas_listener.weight
    integer    Specifies the weight, which determines the portion of requests a backend ECS processes when being compared to other backend ECSs added to the same listener.
  scaling_activity_log.[N].lb_bind_failed_list.[N].listener
    string    Specifies information about a classic load balancer.
  scaling_activity_log.[N].lb_bind_failed_list.[N].failed_reason
    string    Specifies the cause of a load balancer migration failure.
  scaling_activity_log.[N].lb_bind_failed_list.[N].failed_details
    string    Specifies the details of a load balancer migration failure.
  scaling_activity_log.[N].lb_unbind_success_list.[N].lbaas_listener.listener_id
    string    Specifies the listener ID.
  scaling_activity_log.[N].lb_unbind_success_list.[N].lbaas_listener.pool_id
    string    Specifies the backend ECS group ID.
  scaling_activity_log.[N].lb_unbind_success_list.[N].lbaas_listener.protocol_port
    integer    Specifies the backend protocol port, which is the port on which a backend ECS listens for traffic.
  scaling_activity_log.[N].lb_unbind_success_list.[N].lbaas_listener.weight
    integer    Specifies the weight, which determines the portion of requests a backend ECS processes when being compared to other backend ECSs added to the same listener.
  scaling_activity_log.[N].lb_unbind_success_list.[N].listener
    string    Specifies information about a classic load balancer.
  scaling_activity_log.[N].lb_unbind_success_list.[N].failed_reason
    string    Specifies the cause of a load balancer migration failure.
  scaling_activity_log.[N].lb_unbind_success_list.[N].failed_details
    string    Specifies the details of a load balancer migration failure.
  scaling_activity_log.[N].lb_unbind_failed_list.[N].lbaas_listener.listener_id
    string    Specifies the listener ID.
  scaling_activity_log.[N].lb_unbind_failed_list.[N].lbaas_listener.pool_id
    string    Specifies the backend ECS group ID.
  scaling_activity_log.[N].lb_unbind_failed_list.[N].lbaas_listener.protocol_port
    integer    Specifies the backend protocol port, which is the port on which a backend ECS listens for traffic.
  scaling_activity_log.[N].lb_unbind_failed_list.[N].lbaas_listener.weight
    integer    Specifies the weight, which determines the portion of requests a backend ECS processes when being compared to other backend ECSs added to the same listener.
  scaling_activity_log.[N].lb_unbind_failed_list.[N].listener
    string    Specifies information about a classic load balancer.
  scaling_activity_log.[N].lb_unbind_failed_list.[N].failed_reason
    string    Specifies the cause of a load balancer migration failure.
  scaling_activity_log.[N].lb_unbind_failed_list.[N].failed_details
    string    Specifies the details of a load balancer migration failure.
  scaling_activity_log.[N].type
    string    Specifies the type of the scaling action.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 20,
  "scaling_activity_log": [
    {
      "description": "string",
      "desire_value": 0,
      "end_time": "string",
      "id": "string",
      "instance_added_list": [
        {
          "failed_details": "string",
          "failed_reason": "string",
          "instance_config": "string",
          "instance_id": "string",
          "instance_name": "string"
        }
      ],
      "instance_deleted_list": [
        {
          "failed_details": "string",
          "failed_reason": "string",
          "instance_config": "string",
          "instance_id": "string",
          "instance_name": "string"
        }
      ],
      "instance_failed_list": [
        {
          "failed_details": "string",
          "failed_reason": "string",
          "instance_config": "string",
          "instance_id": "string",
          "instance_name": "string"
        }
      ],
      "instance_removed_list": [
        {
          "failed_details": "string",
          "failed_reason": "string",
          "instance_config": "string",
          "instance_id": "string",
          "instance_name": "string"
        }
      ],
      "instance_standby_list": [
        {
          "failed_details": "string",
          "failed_reason": "string",
          "instance_config": "string",
          "instance_id": "string",
          "instance_name": "string"
        }
      ],
      "instance_value": 0,
      "lb_bind_failed_list": [
        {
          "failed_details": "string",
          "failed_reason": "string",
          "lbaas_listener": {
            "listener_id": "string",
            "pool_id": "string",
            "protocol_port": 0,
            "weight": 0
          },
          "listener": "string"
        }
      ],
      "lb_bind_success_list": [
        {
          "failed_details": "string",
          "failed_reason": "string",
          "lbaas_listener": {
            "listener_id": "string",
            "pool_id": "string",
            "protocol_port": 0,
            "weight": 0
          },
          "listener": "string"
        }
      ],
      "lb_unbind_failed_list": [
        {
          "failed_details": "string",
          "failed_reason": "string",
          "lbaas_listener": {
            "listener_id": "string",
            "pool_id": "string",
            "protocol_port": 0,
            "weight": 0
          },
          "listener": "string"
        }
      ],
      "lb_unbind_success_list": [
        {
          "failed_details": "string",
          "failed_reason": "string",
          "lbaas_listener": {
            "listener_id": "string",
            "pool_id": "string",
            "protocol_port": 0,
            "weight": 0
          },
          "listener": "string"
        }
      ],
      "scaling_value": 0,
      "start_time": "string",
      "status": "SUCCESS",
      "type": "string"
    }
  ],
  "start_number": 0,
  "total_number": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
