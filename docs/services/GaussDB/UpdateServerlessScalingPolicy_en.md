# UpdateServerlessScalingPolicy

This API is used to configure custom scale-up policies for a serverless instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/serverless/scaling-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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
  --custom_scaling_config.enlarge_scene.conditions.[N].condition_id
    optional    string    body    **Definition**
    
    Name of a scaling condition.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value cannot be empty and contains a maximum of 32 characters. Only letters, digits, and hyphens (-) are allowed.
    
    **Default Value**
    
    N/A
  --custom_scaling_config.enlarge_scene.conditions.[N].duration
    optional    integer    body    **Definition**
    
    Duration, in milliseconds.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    2000–5000
    
    **Default Value**
    
    N/A
  --custom_scaling_config.enlarge_scene.conditions.[N].interval
    optional    integer    body    **Definition**
    
    Interval, in milliseconds.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    1000–5000
    
    **Default Value**
    
    N/A
  --custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].compare_mode
    optional    string    body    **Definition**
    
    Comparison mode.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    **GT**: greater than
    
    **Default Value**
    
    N/A
  --custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].metric_name
    optional    string    body    **Definition**
    
    Metric name.
    
    **Constraints**
    
    N/A
    
    **Range**
    - **cpuTotalUsage**: CPU usage
    - **memoryTotalUsage**: memory usage
    
    **Default Value**
    
    N/A
  --custom_scaling_config.enlarge_scene.conditions.[N].metric_conditions.[N].metric_value
    optional    integer    body    **Definition**
    
    Threshold for metric reconfiguration.
    
    **Constraints**
    
    The value is 10,000 times the percentage. For example, when the percentage is **50%**, the value is **5000**.
    
    **Range**
    
    6000–8000
    
    **Default Value**
    
    N/A
  --enlarge_step_size
    optional    string    body    **Definition**
    
    Custom scale-up increment.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value is between 2 and half of the maximum compute.
    
    **Default Value**
    
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateServerlessScalingPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateServerlessScalingPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "custom_scaling_config": {
      "enlarge_scene": {
        "conditions": [
          {
            "condition_id": "string",
            "duration": 0,
            "interval": 0,
            "metric_conditions": [
              {
                "compare_mode": "string",
                "metric_name": "string",
                "metric_value": 0
              }
            ]
          }
        ]
      }
    },
    "enlarge_step_size": "string"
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
hcloud GaussDB UpdateServerlessScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
