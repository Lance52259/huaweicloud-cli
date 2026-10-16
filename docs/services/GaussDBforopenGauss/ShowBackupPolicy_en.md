# ShowBackupPolicy

This API is used to query an automated backup policy.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud GaussDBforopenGauss ShowBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backup_policy.keep_days
    integer    Full backup retention days.
  backup_policy.start_time
    string    Full backup time window. The creation of an automated backup will be triggered during the backup time window. This parameter is mandatory except that the automated backup policy is disabled.
    
    The value must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
    
    The **HH** value must be 1 greater than the **hh** value.
    The values of **mm** and **MM** must be the same and must be set to **00**.
  backup_policy.period
    string    Full backup period. An automated backup will be created on the specified days of the week.
    
    The value is a number separated by commas (,), indicating the days of the week.
  backup_policy.differential_priod
    string    Differential backup period. An automated differential backup will be performed on the specified minutes (discarded).
  backup_policy.differential_period
    integer    Differential backup period. An automated differential backup will be performed on the specified minutes.
  backup_policy.rate_limit
    integer    Bandwidth for uploading backup data to OBS during backup. The unit is MB/s. Value range: **0** to **1024**. The default value is **75**. **0** indicates the bandwidth is not limited.
  backup_policy.prefetch_block
    integer    Number of prefetch pages from the modified pages in the disk table file during a differential backup. Value range: **1**-**8192**. Default value: **64**.
  backup_policy.filesplit_size
    integer    Deprecated.
  backup_policy.file_split_size
    integer    Shard size, in GB. Backup files generated during full and differential backups are split based on the shard size. The value must be a multiple of 4. The default value is **4**. **0** indicates the size is not limited.
    
    Value range: **0**-**1024**
  backup_policy.enable_standby_backup
    boolean    Whether to enable backup on a standby node. Value: **true** or **false**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_policy": {
    "keep_days": 7,
    "period": "1,2",
    "start_time": "19:00-20:00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
