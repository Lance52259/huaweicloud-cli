# BatchSetBackupPolicy

This API is used to configure the automated backup policy for instances in batches.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/backups/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --instance_ids.[N]
    required    array<string>    body    **Definition**:
    Instance IDs.
    **Constraints**:
    The value must be in UUID format, exactly 36 characters long, and contain only letters and digits.
  --backup_policy.differential_period
    optional    string    body    **Definition**:
    Interval for automated differential backups.
    **Constraints**:
    N/A
    **Range**:
    The value can be 15, 30, 60, 180, 360, 720, or 1440 minutes.
    **Default Value**:
    N/A
  --backup_policy.enable_standby_backup
    optional    boolean    body    **Definition**:
    Whether to enable backup on a standby node.
    **Constraints**:
    It is not suitable for single-node instances and instances earlier than V2.0-3.100.0.
    **Range**:
    - true：This function is enabled.
    - false：This function is disabled.
    
    **Default Value**:
    N/A
  --backup_policy.file_split_size
    optional    integer    body    **Definition**:
    Size by which full and differential backup files are split.
    **Constraints**:
    The value must be a multiple of 4.
    **Range**:
    0–1024 GB. 0 GB indicates that the size is not limited.
    **Default Value**:
    4GB
  --backup_policy.keep_days
    optional    integer    body    **Definition**:
    Backup retention days.
    **Constraints**:
    N/A
    **Range**:
    1 to 732 days To extend the retention period, contact customer service. Automated backups can be retained for up to 36,500 days.
    **Default Value**:
    N/A
  --backup_policy.period
    optional    string    body    **Definition**:
    Full backup period. An automated full backup is performed on the UTC date of each week.
    **Constraints**:
    - This parameter indicates the date (in UTC) when a backup is performed. For example, if the local backup time is 05:00–06:00 on Monday and Tuesday, and the time zone is UTC+08:00, set the parameter value to 1,7. If the time zone is UTC+04:00, set the value to 1,2.
    - If you set period, you are advised to also set start_time before finalizing the modification to avoid an unexpected backup time window and period in your local time zone.
    
    **Range**:
    1–7. The numbers are separated by commas (,), indicating the days of the week.
    Example Value：
    - 1,2,3,4 1,2,3,4 indicates that the backup period is Monday, Tuesday, Wednesday, and Thursday.
    - 1,2,3,4,5,6,7 1,2,3,4,5,6,7 indicates that an automated backup is performed every day from Monday to Sunday.
    - 1,3,5 indicates that an automated backup is performed on Monday, Wednesday, and Friday.
    
    **Default Value**:
    N/A
  --backup_policy.prefetch_block
    optional    integer    body    **Definition**:
    Number of prefetch pages from the modified pages in the disk table file during a differential backup. When modified pages are adjacent (for example, with a bulk data load), you can set this parameter to a large value. When modified pages are scattered (for example, random update), you can set this parameter to a small value.
    **Constraints**:
    N/A
    **Range**:
    1~8192
    **Default Value**:
    64
  --backup_policy.rate_limit
    optional    integer    body    **Definition**:
    Bandwidth for backing up data. The upload speed is related to the bandwidth.
    **Constraints**:
    N/A
    **Range**:
    0–1024 MB/s. The value 0 indicates no limit.
    **Default Value**:
    75MB/s
  --backup_policy.start_time
    optional    string    body    **Definition**:
    Backup time window. Automated backups will be created during the backup time window.
    **Constraints**:
    - This parameter indicates the time period (in UTC) during which a backup is performed. For example, if the local backup time is 05:00-06:00 and the time zone is UTC+08:00, set the parameter value to 21:00-22:00. If the time zone is UTC+04:00, set the value to 01:00-02:00.
    - If you set start_time, you are advised to also set period before finalizing the modification to avoid an unexpected backup time window and period in your local time zone.
    
    **Range**:
    The value cannot be left blank. It must be a valid value in the hh:mm-HH:MM format. The current time is the UTC time.
    The value of HH must be 1 greater than the value of hh. The values of mm and MM must be the same and must be 00.
    Example value:
    21:00-22:00
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss BatchSetBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss BatchSetBackupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_policy": {
      "differential_period": 30,
      "enable_standby_backup": false,
      "file_split_size": 1000,
      "keep_days": 10,
      "period": "1,2,3,4",
      "prefetch_block": 1000,
      "rate_limit": 20,
      "start_time": "21:00-22:00"
    },
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss BatchSetBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  succeeded_num
    integer    **Definition**:
    Number of instances for which the backup policy is successfully configured.
    **Range**:
    N/A
  failed_num
    integer    **Definition**:
    Number of instances for which the backup policy configuration failed.
    **Range**:
    N/A
  failed_instances.[N].instance_id
    string    **Definition**:
    Instance ID, which uniquely identifies an instance.
    **Range**:
    N/A
  failed_instances.[N].error_message
    string    **Definition**:
    Error message.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "failed_instances": [
    {
      "error_message": "The instance status is abnormal; this operation cannot be performed.",
      "instance_id": "14fc6c06d7e842829ee91d11c6b88b3ain01"
    }
  ],
  "failed_num": 1,
  "succeeded_num": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
