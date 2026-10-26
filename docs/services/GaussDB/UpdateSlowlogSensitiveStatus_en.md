# UpdateSlowlogSensitiveStatus

This API is used to enable or disable Show Original Log for a StarRocks instance.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/starrocks/slowlog-sensitive`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    **Definition**
    
    Instance ID, which uniquely identifies an instance.
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
  --open_slow_log_switch
    required    boolean    body    **Definition**
    
    Whether slow query logs are enabled.
    
    **Constraints**
    
    N/A
    
    **Range**
    - **true**: enabled
    - **false**: disabled
    
    **Default Value**
    
    N/A
```

## Examples

```bash
hcloud GaussDB UpdateSlowlogSensitiveStatus --cli-profile=profileName --project_id=value --instance_id=value --open_slow_log_switch=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
