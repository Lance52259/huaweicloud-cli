# UpdateBackupUsageAlarmConfig

Modify the backup space alarm configuration, including the alarm switch, threshold percentage, and incremental percentage. When disabling the alarm, there is no need to pass the threshold and incremental parameters.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/backups/usage-alarm-config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Description**：
    
    Requested language type.
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    - en-us
    - zh-cn
    
    **Default value**：
    
    en-us。
  --alarm_enabled
    required    string    body    **Description**:
    
    Alarm switch.
    
    **Constraints**:
    
    N/A
    
    **Value range**:
    
    - ON
    - OFF
    
    **Default value**:
    
    N/A
  --increment_percent
    optional    integer    body    **Description**:
    
    Incremental percentage, as a percentage of the free backup space size.
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    1-100。
    
    **Default value**：
    
    10
  --threshold_percent
    optional    integer    body    **Description**:
    
    Threshold percentage, which is the percentage of the free backup space size.
    
    **Constraints**:
    
    N/A
    
    **Value range**:
    
    1-100。
    
    **Default value**:
    
    90
```

## Examples

1. Run `hcloud RDS UpdateBackupUsageAlarmConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpdateBackupUsageAlarmConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "alarm_enabled": "value",
    "increment_percent": 1,
    "threshold_percent": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS UpdateBackupUsageAlarmConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "status": "COMPLETED"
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
