# UpdateBackupUsageAlarmConfig

Modify the backup space alarm configuration, including the alarm switch, threshold percentage, and incremental percentage. When disabling the alarm, there is no need to pass the threshold and incremental parameters.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/backups/usage-alarm-config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS UpdateBackupUsageAlarmConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS UpdateBackupUsageAlarmConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS UpdateBackupUsageAlarmConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
