# SetNewBackupPolicy

This API is used to configure an automated backup policy.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `PUT /v3.1/{{project_id}}/instances/{{instance_id}}/backups/policy`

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
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --backup_policy.differential_period
    required    string    body    **Definition**:
    Differential backup interval. Interval between each automatic differential backup.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --backup_policy.keep_days
    required    integer    body    **Definition**:
    Retention days for specific backup files.
    **Constraints**:
    N/A
    **Range**:
    1–732. If the backup_strategy field is not specified in the request body, keep_days in the response body is set to 7 days by default.
    **Default Value**:
    N/A
  --backup_policy.period
    required    string    body    **Definition**:
    Full backup period configuration. Automatic full backups are performed on the corresponding UTC dates each week.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --backup_policy.start_time
    required    string    body    **Definition**:
    Backup time window. Automated backups will be created during the backup time window.
    **Constraints**:
    N/A
    **Range**:
    The value cannot be left blank. It must be a valid value in the hh:mm-HH:MM format. The current time is the UTC time.    The HH value must be 1 greater than the hh value.  The values of mm and MM must be the same and must be set to 00.   Example value:    08:00-09:00  23:00-00:00   If backup_strategy in the request body is left blank, 02:00-03:00 is returned for start_time by default.
    **Default Value**:
    N/A
  --backup_policy.enable_standby_backup
    optional    boolean    body    **Definition**:
    Whether to enable standby node backup.
    **Constraints**:
    N/A
    **Range**:
    true: This function is enabled.  false: This function is disabled.
    **Default Value**:
    N/A
  --backup_policy.file_split_size
    optional    integer    body    **Definition**:
    Shard size, in GB.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --backup_policy.prefetch_block
    optional    integer    body    **Definition**:
    Number of differential prefetch pages.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --backup_policy.rate_limit
    optional    integer    body    **Definition**:
    Backup flow control, in MB/s.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss SetNewBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss SetNewBackupPolicy --skeleton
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
hcloud GaussDBforopenGauss SetNewBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
