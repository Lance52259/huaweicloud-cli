# CreateAutoScalingPolicy

This API is used to create an auto scaling policy.

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/autoscaling-policy/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --node_group_name
    required    string    body    Node group name. This parameter is mandatory. If **resource_pool_name** is set to **default**, the auto policies are created by node group. If **resource_pool_name** is not set to **default**, policies of the resource pool corresponding to the node group are created.
  --resource_pool_name
    required    string    body    Name of a resource pool This parameter is mandatory. If the cluster version does not support auto scaling for a specified resource pool, set this parameter to **default**. If this parameter is not **default**, the auto scaling policy of the specified resource pool is deleted.
  --auto_scaling_policy.auto_scaling_enable
    optional    boolean    body    Whether to enable the auto scaling rule.
  --auto_scaling_policy.max_capacity
    optional    integer    body    Maximum number of nodes in the node group.
    Value range: [0, 500]
  --auto_scaling_policy.min_capacity
    optional    integer    body    Minimum number of nodes left in the node group.
    Value range: [0, 500]
  --auto_scaling_policy.resources_plans.[N].effective_days.[N]
    optional    array<string>    body    Effective date of a resource plan. If this parameter is left blank, it indicates that the resource plan takes effect every day. The options are as follows:
    MONDAY, TUESDAY, WEDNESDAY, THURSDAY, FRIDAY, SATURDAY, and SUNDAY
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
    This trigger condition makes a judgment according to the value of the metric. The value contains a maximum of 64 characters.
  --auto_scaling_policy.rules.[N].trigger.metric_value
    optional    string    body    Metric threshold.
    The value must be an integer or a number with two decimal places.
  --auto_scaling_policy.tags.[N].key
    optional    string    body    Tag key.
  --auto_scaling_policy.tags.[N].value
    optional    string    body    Tag value.
```

## Examples

1. Run `hcloud MRS CreateAutoScalingPolicy/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS CreateAutoScalingPolicy/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auto_scaling_policy": {
      "auto_scaling_enable": true,
      "max_capacity": 1,
      "min_capacity": 1,
      "resources_plans": [
        {
          "effective_days": [
            {}
          ],
          "end_time": "value",
          "max_capacity": 1,
          "min_capacity": 1,
          "period_type": "value",
          "start_time": "value"
        }
      ],
      "rules": [
        {
          "adjustment_type": "value",
          "cool_down_minutes": 1,
          "description": "value",
          "name": "value",
          "scaling_adjustment": 1,
          "trigger": {
            "comparison_operator": "value",
            "evaluation_periods": 1,
            "metric_name": "value",
            "metric_value": "value"
          }
        }
      ],
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    },
    "node_group_name": "value",
    "resource_pool_name": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS CreateAutoScalingPolicy/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
