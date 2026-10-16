# ShowServerlessScalingPolicy

This API is used to query custom scale-up policies of a serverless instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/serverless/scaling-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    
    Request language type.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    - en-us
    - zh-cn
    
    **Default Value**
    
    en-us
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

```bash
hcloud GaussDB ShowServerlessScalingPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  enlarge_step_size
    string    **Definition**
    
    Custom scale-up increment.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value is between 2 and half of the maximum compute.
    
    **Default Value**
    
    N/A
  custom_scaling_config.enlarge_scene.conditions.[N].condition_id
    string    **Definition**
    
    Name of a scaling condition.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value cannot be empty and contains a maximum of 32 characters. Only letters, digits, and hyphens (-) are allowed.
    
    **Default Value**
    
    N/A
  custom_scaling_config.enlarge_scene.conditions.[N].duration
    integer    **Definition**
    
    Duration, in milliseconds.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    2000–5000
    
    **Default Value**
    
    N/A
  custom_scaling_config.enlarge_scene.conditions.[N].interval
    integer    **Definition**
    
    Interval, in milliseconds.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    1000–5000
    
    **Default Value**
    
    N/A
  custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].metric_name
    string    **Definition**
    
    Metric name.
    
    **Constraints**
    
    N/A
    
    **Range**
    - **cpuTotalUsage**: CPU usage
    - **memoryTotalUsage**: memory usage
    
    **Default Value**
    
    N/A
  custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].metric_value
    integer    **Definition**
    
    Threshold for metric reconfiguration.
    
    **Constraints**
    
    The value is 10,000 times the percentage. For example, when the percentage is **50%**, the value is **5000**.
    
    **Range**
    
    6000–8000
    
    **Default Value**
    
    N/A
  custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].compare_mode
    string    **Definition**
    
    Comparison mode.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    **GT**: greater than
    
    **Default Value**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "custom_scaling_config": {
    "enlarge_scene": {
      "conditions": [
        {
          "condition_id": "enlarge-custom-01",
          "duration": 3000,
          "interval": 1000,
          "metric_conditions": [
            {
              "compare_mode": "GT",
              "metric_name": "cpuTotalUsage",
              "metric_value": 8000
            }
          ]
        },
        {
          "condition_id": "enlarge-custom-02",
          "duration": 5000,
          "interval": 2000,
          "metric_conditions": [
            {
              "compare_mode": "GT",
              "metric_name": "cpuTotalUsage",
              "metric_value": 6000
            }
          ]
        },
        {
          "condition_id": "enlarge-custom-03",
          "duration": 3000,
          "interval": 2000,
          "metric_conditions": [
            {
              "compare_mode": "GT",
              "metric_name": "memoryTotalUsage",
              "metric_value": 8000
            }
          ]
        }
      ]
    }
  },
  "enlarge_step_size": "2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
