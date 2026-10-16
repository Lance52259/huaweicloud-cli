# ShowAutoScalingPolicy

This API is used to view all auto scaling policies of a specified cluster.

- Service: MRS (MRS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/autoscaling-policy/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
