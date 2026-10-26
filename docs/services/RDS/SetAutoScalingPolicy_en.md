# SetAutoScalingPolicy

Update the auto scaling policy, including scale-up and scale-down.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/auto-scaling/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Language type.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - en-us
    - zh-cn
    
    **Default**：
    
    en-us。
  --instance_id
    required    string    path    **Description**：
    
    Instance ID.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --status
    required    string    body    **Description**：
    
    Whether to enable auto scaling.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - ON: enable auto scaling
    - OFF: disable auto scaling
    
    **Default**：
    
    None.
  --enlarge_threshold
    optional    integer    body    **Description**：
    
    Auto scale-up trigger threshold, in percentage.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    50-100
    
    **Default**：
    
    None.
  --max_flavor
    optional    string    body    **Description**：
    
    Maximum scaling specification upper limit.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --min_flavor
    optional    string    body    **Description**：
    
    Minimum scaling specification lower limit.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --monitor_cycle
    optional    integer    body    **Description**：
    
    Observation window, in seconds.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    300-1800
    
    **Default**：
    
    None.
  --read_only_scaling_strategy.max_read_only_count
    optional    string    body    **Description**：
    
    Maximum number of read-only nodes.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --read_only_scaling_strategy.min_read_only_count
    optional    string    body    **Description**：
    
    Minimum number of read-only nodes.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --read_only_scaling_strategy.read_only_enlarge_enabled
    optional    string    body    **Description**：
    
    Read-only scale-out switch.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - ON: enabled
    - OFF: disabled
    
    **Default**：
    
    None.
  --read_only_scaling_strategy.read_only_enlarge_threshold
    optional    string    body    **Description**：
    
    Read-only scale-out threshold.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --read_only_scaling_strategy.read_only_flavor
    optional    string    body    **Description**：
    
    New read-only specification for scale-out.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --read_only_scaling_strategy.read_only_monitor_cycle
    optional    string    body    **Description**：
    
    Observation window, in seconds.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - 120
    - 300
    - 600
    - 900
    - 1800
    
    **Default**：
    
    None.
  --read_only_scaling_strategy.read_only_reduce_enabled
    optional    string    body    **Description**：
    
    Read-only scale-in switch.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - ON: enabled
    - OFF: disabled
    
    **Default**：
    
    None.
  --read_only_scaling_strategy.read_only_reduce_threshold
    optional    string    body    **Description**：
    
    Read-only scale-in threshold.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  --read_only_scaling_strategy.read_only_silence_cycle
    optional    string    body    **Description**：
    
    Silence period, in seconds.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - 300
    - 600
    - 1800
    - 3600
    - 7200
    - 10800
    - 86400
    - 604800
    
    **Default**：
    
    None.
  --reduce_enabled
    optional    string    body    **Description**：
    
    Auto scale-down status.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - ON: auto scale-down enabled
    - OFF: auto scale-down disabled
    
    **Default**：
    
    None.
  --reduce_threshold
    optional    integer    body    **Description**：
    
    Auto scale-down trigger threshold.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    10-30
    
    **Default**：
    
    None.
  --silence_cycle
    optional    integer    body    **Description**：
    
    Silence period, in seconds.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    300-604800
    
    **Default**：
    
    None.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS SetAutoScalingPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetAutoScalingPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enlarge_threshold": 1,
    "max_flavor": "value",
    "min_flavor": "value",
    "monitor_cycle": 1,
    "read_only_scaling_strategy": {
      "max_read_only_count": "value",
      "min_read_only_count": "value",
      "read_only_enlarge_enabled": "value",
      "read_only_enlarge_threshold": "value",
      "read_only_flavor": "value",
      "read_only_monitor_cycle": "value",
      "read_only_reduce_enabled": "value",
      "read_only_reduce_threshold": "value",
      "read_only_silence_cycle": "value"
    },
    "reduce_enabled": "value",
    "reduce_threshold": 1,
    "silence_cycle": 1,
    "status": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS SetAutoScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    **Description**：
    
    Instance ID.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    None.
    
    **Default**：
    
    None.
  status
    string    **Description**：
    
    Whether to enable auto scaling.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - ON: enable auto scaling
    - OFF: disable auto scaling
    
    **Default**：
    
    None.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "string",
  "status": "string"
}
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
