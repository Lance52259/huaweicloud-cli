# ShowAutoScalingPolicy

This API is used to view all auto scaling policies of a specified cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/autoscaling-policy/{{cluster_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the cluster ID, see [Obtaining a Cluster ID](https://support.huaweicloud.com/intl/en-us/api-mrs/mrs_02_9001.html).
```

## Examples

```bash
hcloud MRS ShowAutoScalingPolicy/v2 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].auto_scaling_policy.auto_scaling_enable
    boolean    Whether to enable the auto scaling rule.
  [N].auto_scaling_policy.max_capacity
    integer    Maximum number of nodes in the node group.
    Value range: [0, 500]
  [N].auto_scaling_policy.min_capacity
    integer    Minimum number of nodes left in the node group.
    Value range: [0, 500]
  [N].auto_scaling_policy.resources_plans.[N].effective_days.[N]
    array<string>    枚举值：
    - MONDAY
    - TUESDAY
    - WEDNESDAY
    - THURSDAY
    - FRIDAY
    - SATURDAY
    - SUNDAY
  [N].auto_scaling_policy.resources_plans.[N].end_time
    string    End time of a resource plan. The value is in the same format as that of **start_time**. The interval between **end_time** and **start_time** must be greater than or equal to 30 minutes.
  [N].auto_scaling_policy.resources_plans.[N].max_capacity
    integer    Maximum number of the preserved nodes in a node group in a resource plan.
    
    Value range: 0 to 500
  [N].auto_scaling_policy.resources_plans.[N].min_capacity
    integer    Minimum number of the preserved nodes in a node group in a resource plan.
    
    Value range: 0 to 500
  [N].auto_scaling_policy.resources_plans.[N].period_type
    string    Period type of a resource plan. Currently, only the following period type is supported:
    
    daily
  [N].auto_scaling_policy.resources_plans.[N].start_time
    string    Start time of a resource plan. The value is in the format of **hour:minute**, indicating that the time ranges from 0:00 to 23:59.
  [N].auto_scaling_policy.rules.[N].adjustment_type
    string    Auto scaling rule adjustment type.
    
    Enums:
    - scale_out: cluster scale-out
    - scale_in: cluster scale-in
  [N].auto_scaling_policy.rules.[N].cool_down_minutes
    integer    Cluster cooling time after an auto scaling rule is triggered, when no auto scaling operation is performed. The unit is minute.
    
    Value range: 0 to 10,080. One week is equal to 10,080 minutes.
  [N].auto_scaling_policy.rules.[N].description
    string    Description about an auto scaling rule.
    
    It contains a maximum of 1,024 characters.
  [N].auto_scaling_policy.rules.[N].name
    string    Name of an auto scaling rule.
    
    It contains only 1 to 64 letters, digits, hyphens (-), and underscores (_).
    
    Rule names must be unique in a node group.
  [N].auto_scaling_policy.rules.[N].scaling_adjustment
    integer    Number of nodes that can be adjusted once.
    
    Value range: 1 to 100
  [N].auto_scaling_policy.rules.[N].trigger.comparison_operator
    string    Metric judgment logic operator. The options are as follows:
    - LT: less than
    - GT: greater than
    - LTOE: less than or equal to
    - GTOE: greater than or equal to
  [N].auto_scaling_policy.rules.[N].trigger.evaluation_periods
    integer    Number of consecutive five-minute periods, during which a metric threshold is reached.
    
    Value range: 1 to 288
  [N].auto_scaling_policy.rules.[N].trigger.metric_name
    string    Metric name.
    This trigger condition makes a judgment according to the value of the metric. The value contains a maximum of 64 characters.
  [N].auto_scaling_policy.rules.[N].trigger.metric_value
    string    Metric threshold.
    The value must be an integer or a number with two decimal places.
  [N].auto_scaling_policy.tags.[N].key
    string    Tag key.
  [N].auto_scaling_policy.tags.[N].value
    string    Tag value.
  [N].node_group_name
    string    Node group name. This parameter is mandatory. If **resource_pool_name** is set to **default**, the auto policies are created by node group. If **resource_pool_name** is not set to **default**, policies of the resource pool corresponding to the node group are created.
  [N].resource_pool_name
    string    Name of a resource pool This parameter is mandatory. If the cluster version does not support auto scaling for a specified resource pool, set this parameter to **default**. If this parameter is not **default**, the auto scaling policy of the specified resource pool is deleted.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "auto_scaling_policy": {
      "auto_scaling_enable": true,
      "max_capacity": 1,
      "min_capacity": 0,
      "resources_plans": [
        {
          "effective_days": [
            "SUNDAY"
          ],
          "end_time": "13:00",
          "max_capacity": 3,
          "min_capacity": 2,
          "period_type": "daily",
          "start_time": "12:00"
        }
      ],
      "rules": [
        {
          "adjustment_type": "scale_out",
          "cool_down_minutes": 5,
          "description": "",
          "name": "default-expand-1",
          "scaling_adjustment": 1,
          "trigger": {
            "comparison_operator": "GTOE",
            "evaluation_periods": 1,
            "metric_name": "YARNAppRunning",
            "metric_value": "100"
          }
        }
      ]
    },
    "node_group_name": "task_node_analysis_group",
    "resource_pool_name": "default"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
