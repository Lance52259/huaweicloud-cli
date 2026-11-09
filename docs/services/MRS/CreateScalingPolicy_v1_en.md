# CreateScalingPolicy

This API is used to configure an auto scaling rule.

 You can also create an auto scaling rule using the APIs for creating a cluster and executing a job.


- Service: MRS (MRS)
- API Version: v1
- Request: `POST /v1.1/{{project_id}}/autoscaling-policy/{{cluster_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --auto_scaling_policy.auto_scaling_enable
    required    boolean    body    Whether to enable the auto scaling rule.
  --auto_scaling_policy.max_capacity
    required    integer    body    Maximum number of nodes in the node group.
    
     Value range: 0 to 500
  --auto_scaling_policy.min_capacity
    required    integer    body    Minimum number of nodes left in the node group.
    
     Value range: 0 to 500
  --node_group
    required    string    body    Type of the node to which an auto scaling rule applies. Currently, only task nodes support auto scaling rules.
  --auto_scaling_policy.exec_scripts.[N].action_stage
    optional    string    body    Time when a script is executed.
    
     Enums:
     - before_scale_out: before scale-out
     - before_scale_in: before scale-in
     - after_scale_out: after scale-out
     - after_scale_in: after scale-in
  --auto_scaling_policy.exec_scripts.[N].active_master
    optional    boolean    body    Whether the custom automation script runs only on the active master node.
    
    The default value is **false**, indicating that the custom automation script can run on all master nodes.
  --auto_scaling_policy.exec_scripts.[N].fail_action
    optional    string    body    Whether to continue to execute subsequent scripts and create a cluster if the custom automation script fails to be executed.
    
     Note:
    
     - You are advised to set this parameter to **continue** in the commissioning phase so that the cluster can continue to be installed and started no matter whether the custom automation script is executed successfully.
    
     - The scale-in operation cannot be undone. Therefore, **fail_action** must be set to **continue** for the scripts that are executed after scale-in.
    
     Enums:
     - continue: Continue to execute subsequent scripts.
     - errorout: Stop the action.
  --auto_scaling_policy.exec_scripts.[N].name
    optional    string    body    Name of a custom automation script. It must be unique in a same cluster.
    
     The value can contain only digits, letters, spaces, hyphens (-), and underscores (_) and must not start with a space.
    
     The value can contain 1 to 64 characters.
  --auto_scaling_policy.exec_scripts.[N].nodes.[N]
    optional    array<string>    body    Type of a node where the custom automation script is executed. The node type can be master, core, or task.
  --auto_scaling_policy.exec_scripts.[N].parameters
    optional    string    body    Parameters of a custom automation script.
    
     Multiple parameters are separated by space.
     The following predefined system parameters can be passed:
     - ${mrs_scale_node_num}: Number of the nodes to be added or removed
     - ${mrs_scale_type}: Scaling type. The value can be **scale_out** or **scale_in**.
     - ${mrs_scale_node_hostnames}: Hostnames of the nodes to be added or removed
     - ${mrs_scale_node_ips}: IP addresses of the nodes to be added or removed
     - ${mrs_scale_rule_name}: Name of the rule that triggers auto scaling
    
    
     Other user-defined parameters are used in the same way as those of common shell scripts. Parameters are separated by space.
  --auto_scaling_policy.exec_scripts.[N].uri
    optional    string    body    Path of a custom automation script. Set this parameter to an OBS bucket path or a local VM path.
    
     - OBS bucket path: Enter a script path manually. Example: s3a://XXX/scale.sh
    
     - Local VM path: Enter a script path. The script path must start with a slash (/) and end with **.sh**.
  --auto_scaling_policy.resources_plans.[N].end_time
    optional    string    body    End time of a resource plan. The value is in the same format as that of **start_time**. The interval between **end_time** and **start_time** must be greater than or equal to 30 minutes.
  --auto_scaling_policy.resources_plans.[N].max_capacity
    optional    integer    body    Maximum number of the preserved nodes in a node group in a resource plan.
    
     Value range: 0 to 500
  --auto_scaling_policy.resources_plans.[N].min_capacity
    optional    integer    body    Minimum number of the preserved nodes in a node group in a resource plan.
    
     Value range: 0 to 500
  --auto_scaling_policy.resources_plans.[N].period_type
    optional    string    body    Period type of a resource plan. Currently, only the following period type is supported:
    
    daily
  --auto_scaling_policy.resources_plans.[N].start_time
    optional    string    body    Start time of a resource plan. The value is in the format of **hour:minute**, indicating that the time ranges from 0:00 to 23:59.
  --auto_scaling_policy.rules.[N].adjustment_type
    optional    string    body    Auto scaling rule adjustment type.
    
     Enums:
     - scale_out: cluster scale-out
     - scale_in: cluster scale-in
  --auto_scaling_policy.rules.[N].cool_down_minutes
    optional    integer    body    Cluster cooling time after an auto scaling rule is triggered, when no auto scaling operation is performed. The unit is minute.
    
     Value range: 0 to 10,080. One week is equal to 10,080 minutes.
  --auto_scaling_policy.rules.[N].description
    optional    string    body    Description about an auto scaling rule.
    
     It contains a maximum of 1,024 characters.
  --auto_scaling_policy.rules.[N].name
    optional    string    body    Name of an auto scaling rule.
    
     It contains only 1 to 64 letters, digits, hyphens (-), and underscores (_).
    
     Rule names must be unique in a node group.
  --auto_scaling_policy.rules.[N].scaling_adjustment
    optional    integer    body    Number of nodes that can be adjusted once.
    
     Value range: 1 to 100
  --auto_scaling_policy.rules.[N].trigger.comparison_operator
    optional    string    body    Metric judgment logic operator. The options are as follows:
    
    - LT: less than
    - GT: greater than
    - LTOE: less than or equal to
    - GTOE: greater than or equal to
  --auto_scaling_policy.rules.[N].trigger.evaluation_periods
    optional    integer    body    Number of consecutive five-minute periods, during which a metric threshold is reached.
    
    Value range: 1 to 288
  --auto_scaling_policy.rules.[N].trigger.metric_name
    optional    string    body    Metric name.
    
    This trigger condition makes a judgment according to the value of the metric.
    
     The value contains a maximum of 64 characters.
  --auto_scaling_policy.rules.[N].trigger.metric_value
    optional    string    body    Metric threshold.
    
    The value must be an integer or a number with two decimal places.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud MRS CreateScalingPolicy/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS CreateScalingPolicy/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "auto_scaling_policy": {
      "auto_scaling_enable": true,
      "exec_scripts": [
        {
          "action_stage": "before_scale_out",
          "active_master": true,
          "fail_action": "continue",
          "name": "string",
          "nodes": [
            {}
          ],
          "parameters": "string",
          "uri": "string"
        }
      ],
      "max_capacity": 0,
      "min_capacity": 0,
      "resources_plans": [
        {
          "end_time": "string",
          "max_capacity": 0,
          "min_capacity": 0,
          "period_type": "string",
          "start_time": "string"
        }
      ],
      "rules": [
        {
          "adjustment_type": "scale_out",
          "cool_down_minutes": 0,
          "description": "string",
          "name": "string",
          "scaling_adjustment": 0,
          "trigger": {
            "comparison_operator": "string",
            "evaluation_periods": 0,
            "metric_name": "string",
            "metric_value": "string"
          }
        }
      ]
    },
    "node_group": "task_node_default_group"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud MRS CreateScalingPolicy/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result. - succeeded: The operation is successful. - Error codes returned upon operation failures. For details, see [Error Codes](https://support.huaweicloud.com/en-us/api-mrs/ErrorCode.html)."
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "succeeded"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
