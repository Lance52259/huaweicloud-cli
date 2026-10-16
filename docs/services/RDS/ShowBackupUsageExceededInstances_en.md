# ShowBackupUsageExceededInstances

This API is used to query the instances whose backup space usage exceeds the alarm threshold in the current project and account.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups/usage-alarm/exceeded-instances`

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
  --limit
    optional    integer    query    **Description**：
    
    Query the number of records.
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    1-100。
    
    **Default value**：
    
    100。
  --offset
    optional    integer    query    **Description**：
    
    Index position and offset.
    
    **Constraints**：
    
    N/A
    
    **Value range**：
    
    0 and above.
    
    **Default value**：
    
    0。
```

## Examples

```bash
hcloud RDS ShowBackupUsageExceededInstances --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "instance_id": "3b2f4a5e-6b7c-8d9e-0f1a-2b3c4d5e6f7a",
      "obs_free_backup_space_gb": 40,
      "obs_usage_gb": 80.5,
      "snapshot_free_backup_space_gb": 40,
      "snapshot_usage_gb": 45.3
    }
  ],
  "total": 1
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
