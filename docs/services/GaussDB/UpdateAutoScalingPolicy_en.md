# UpdateAutoScalingPolicy

This API is used to configure an auto scaling policy.

- Service: GaussDB (GaussDB)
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
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --instance_id
    required    string    path    Instance ID, which is compliant with the UUID format.
  --scaling_strategy.flavor_switch
    required    string    body    Whether instance specifications can be automatically scaled up or down.
    - **ON**: Instance specifications can be automatically scaled up or down.
    - **OFF**: Instance specifications cannot be automatically scaled up or down.
  --scaling_strategy.read_only_switch
    required    string    body    Whether the function for adding or deleting read replicas is enabled. Ensure that there is only one proxy instance. For details on how to create a proxy instance, see [Creating a Proxy Instance](https://support.huaweicloud.com/intl/en-us/api-taurusdb/CreateGaussMySqlProxy.html).
    - **ON**: enabled
    - **OFF**: disabled
  --status
    required    string    body    Whether auto scaling is enabled.
    
    **Range**
    
    - **ON**: enabled
    - **OFF**: disabled
  --enlarge_threshold
    optional    integer    body    Average CPU usage (%).
    
    Value range: 50–100.
    
    This parameter is mandatory when **status** is set to **ON**.
  --max_flavor
    optional    string    body    Maximum specifications. This parameter is mandatory when the instance specifications are automatically scaled up or down.
  --max_read_only_count
    optional    integer    body    Maximum number of read replicas. This parameter is mandatory when the function for adding or deleting read replicas is enabled.
  --monitor_cycle
    optional    integer    body    Observation period, in seconds.
    During the entire observation period, if the average CPU usage is greater than or equal to the preset value, a scale-up is triggered.
    
    Value: **300**, **600**, **900**, or **1800**.
    
    This parameter is mandatory when **status** is set to **ON**.
  --read_only_weight
    optional    integer    body    Read weight of the read replica. This parameter is mandatory when the function for adding or deleting read replicas is enabled.
  --reduce_enabled
    optional    boolean    body    Whether to enable auto scale-down. This parameter is mandatory when auto scaling is enabled.
    - **true**: yes
    - **false**: no
  --reduce_threshold
    optional    integer    body    **Definition**
    
    Average CPU usage threshold (%) for auto scale-down.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    10–30
    
    **Default Value**
    
    N/A
  --silence_cycle
    optional    integer    body    Silent period, in seconds.
    It indicates the minimum interval between two auto scale-up operations or two auto scale-down operations.
    
    Value: **300**, **600**, **1800**, **3600**, **7200**, **10800**, **86400**, or **604800**.
    
    This parameter is mandatory when **status** is set to **ON**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateAutoScalingPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateAutoScalingPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "enlarge_threshold": 0,
    "max_flavor": "string",
    "max_read_only_count": 0,
    "monitor_cycle": 5,
    "read_only_weight": 0,
    "reduce_enabled": true,
    "reduce_threshold": 0,
    "scaling_strategy": {
      "flavor_switch": "string",
      "read_only_switch": "string"
    },
    "silence_cycle": 3,
    "status": "ON"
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
hcloud GaussDB UpdateAutoScalingPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    Instance ID.
  instance_name
    string    Instance name.
  switch_status.scaling_switch
    string    Whether auto scaling is enabled.
    
    **Range**
    
    - **ON**: enabled
    - **OFF**: disabled
  switch_status.flavor_switch
    string    Whether instance specifications can be automatically scaled up or down.
    
    **Range**
    
    - **ON**: Instance specifications can be automatically scaled up or down.
    - **OFF**: Instance specifications cannot be automatically scaled up or down.
  switch_status.read_only_switch
    string    Whether the function for adding or deleting read replicas is enabled.
    
    **Range**
    
    - **ON**: enabled
    - **OFF**: disabled
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "61a4ea66210545909d74a05c27a7179ein07",
  "instance_name": "gauss-test-1",
  "switch_status": {
    "flavor_switch": "ON",
    "read_only_switch": "ON",
    "scaling_switch": "ON"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
