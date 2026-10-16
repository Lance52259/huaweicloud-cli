# ShowBackupUsage

This API is used to query the backup usage overview.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/backups/backup-usage`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
    
    en-us.
  --engine
    optional    string    query    **Description**：
    
    Engine name. Only RDS for MySQL and RDS for MariaDB are supported for filtering.
    
    **Limitations**：
    
    None.
    
    **Range**：
    
    - mysql
    - mariadb
    
    **Default**：
    
    None.
```

## Examples

```bash
hcloud RDS ShowBackupUsage --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_use_space": 800,
  "db_use_space": 300,
  "offsite_use_space": 100,
  "rds_snapshot_use_space": 400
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
