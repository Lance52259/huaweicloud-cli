# ShowAutoScalingPolicy

This API is used to query an auto scaling policy.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auto-scaling/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
```

## Examples

```bash
hcloud GaussDB ShowAutoScalingPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of an auto scaling policy.
  instance_id
    string    Instance ID.
  instance_name
    string    Instance name.
  status
    string    Whether auto scaling is enabled.
    
    **Range**
    
    - **ON**: enabled
    - **OFF**: disabled
  monitor_cycle
    integer    Observation period, in seconds.
    During the entire observation period, if the average CPU usage is greater than or equal to the preset value, a scale-up is triggered.
  silence_cycle
    integer    Silent period, in seconds.
    It indicates the minimum interval between two auto scale-up operations or two auto scale-down operations.
  enlarge_threshold
    integer    Average CPU usage (%).
  max_flavor
    string    Maximum specifications.
  reduce_enabled
    boolean    Whether auto scale-down is enabled.
    
    **Range**
    
    - **true**: enabled
    - **false**: disabled
  reduce_threshold
    integer    **Definition**
    
    Average CPU usage threshold (%) for auto scale-down.
    
    **Range**
    
    10–30
  min_flavor
    string    Minimum specifications.
  silence_start_at
    string    Start time of the silent period (end time of the last change).
    
    The format is yyyy-mm-ddThh:mm:ssZ. **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  scaling_strategy.flavor_switch
    string    Whether instance specifications can be automatically scaled up or down.
    - **ON**: Instance specifications can be automatically scaled up or down.
    - **OFF**: Instance specifications cannot be automatically scaled up or down.
  scaling_strategy.read_only_switch
    string    Whether the function for adding or deleting read replicas is enabled.
    - **ON**: enabled
    - **OFF**: disabled
  max_read_only_count
    integer    Maximum number of read replicas.
  min_read_only_count
    integer    Minimum number of read replicas.
  read_only_weight
    integer    Read weight of the read replica.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
