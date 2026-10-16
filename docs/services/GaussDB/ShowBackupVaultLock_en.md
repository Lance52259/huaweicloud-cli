# ShowBackupVaultLock

This API is used to query backup compliance lock configurations.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/vault-lock`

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
    
    To obtain this value, see [Querying DB Instances](https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html).
    
    **Constraints**
    
    N/A
    
    **Range**
    
    The value contains 36 characters with a suffix of **in07**. Only letters and digits are allowed.
    
    **Default Value**
    
    N/A
```

## Examples

```bash
hcloud GaussDB ShowBackupVaultLock --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backup_vaultlock_info.lock_retention_days
    integer    **Definition**
    
    Retention period of the compliance lock, in days.
    
    **Range**
    
    1–36500
  backup_vaultlock_info.lock_policy
    boolean    **Definition**
    
    Compliance lock policy.
    
    **Range**
    
    - **true**: The compliance lock is enabled.
    - **false**: The compliance lock is disabled.
  backup_vaultlock_info.lock_start_time
    integer    **Definition**
    
    Start time of the compliance lock, in timestamp format.
    
    **Range**
    
    N/A
  backup_vaultlock_info.lock_end_time
    integer    **Definition**
    
    End time of the compliance lock, in timestamp format.
    
    **Range**
    
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_vaultlock_info": {
    "lock_end_time": 1773647569000,
    "lock_policy": true,
    "lock_retention_days": 7,
    "lock_start_time": 1773042769955
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
