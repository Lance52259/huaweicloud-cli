# ShowBackupUsageAlarmConfig

Query the alarm configuration for backup space. If no configuration is set, the default value is returned. When the alarm is disabled, only the alarm_enabled field is returned.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups/usage-alarm-config`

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
```

## Examples

```bash
hcloud RDS ShowBackupUsageAlarmConfig --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_enabled": "ON",
  "increment_percent": 10,
  "threshold_percent": 90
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
