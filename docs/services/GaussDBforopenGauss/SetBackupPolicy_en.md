# SetBackupPolicy

This API is used to configure an automated backup policy.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/policy`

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
    required    string    path    Instance ID, which is compliant with the UUID format.
  --backup_policy.differential_period
    required    string    body    Differential backup interval. Interval for performing a differential backup.
    
    Value: **15**, **30**, **60**, **180**, **360**, **720**, or **1440**. Unit: minute.
    
    Example value: **30**
  --backup_policy.keep_days
    required    integer    body    Backup retention days.
    
    Value range: **1**-**732**
  --backup_policy.period
    required    string    body    Full backup period. An automated full backup will be created on the specified days of the week. The value is a number separated by commas (,), indicating the days of the week. For example, **1,2,3,4** indicates that the backup period is Monday, Tuesday, Wednesday, and Thursday.
  --backup_policy.start_time
    required    string    body    Backup time window. The creation of an automated backup will be triggered during the backup time window.
    
    The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
    
    The value of **HH** must be 1 greater than the value of **hh**. The values of **mm** and **MM** must be the same and must be **00**.
    
    Example value:
    
    **21:00-22:00**
  --backup_policy.enable_standby_backup
    optional    boolean    body    Whether to enable backup on a standby node. Value: **true** or **false**.
  --backup_policy.file_split_size
    optional    integer    body    Shard size, in GB. Backup files generated during full and differential backups are split based on the shard size. The value must be a multiple of 4. The default value is **4**. **0** indicates the size is not limited.
    
    Value range: **0**-**1024**
  --backup_policy.filesplit_size
    optional    integer    body    Deprecated.
  --backup_policy.prefetch_block
    optional    integer    body    Number of prefetch pages from the modified pages in the disk table file during a differential backup. When modified pages are adjacent (for example, with a bulk data load), you can set this parameter to a large value. When modified pages are scattered (for example, random update), you can set this parameter to a small value.Value range: **1**–**8192**
  --backup_policy.rate_limit
    optional    integer    body    Bandwidth for backing up data.
    
    Value range: **0**-**1024**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss SetBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss SetBackupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_policy": {
      "differential_period": "30",
      "enable_standby_backup": true,
      "file_split_size": 4,
      "filesplit_size": 4,
      "keep_days": "7",
      "period": "1,2,3,4",
      "prefetch_block": 64,
      "rate_limit": 0,
      "start_time": "21:00-22:00"
    }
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
hcloud GaussDBforopenGauss SetBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
