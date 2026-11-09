# SetBackupPolicy

This API is used to set an automated backup policy.

- Service: DDS (DDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --backup_policy.enable_incremental_backup
    optional    boolean    body    Whether to enable incremental backup. If this parameter is not transferred, the incremental backup status remains unchanged. After incremental backup is enabled, the system automatically performs an incremental backup. The values and constraints of incremental backup are as follows:
    - false: Incremental backup is disabled. If incremental backup is disabled, the previous incremental backups will be deleted.
    - true: Incremental backup is enabled. After incremental backup is enabled, a full backup is triggered.
  --backup_policy.keep_days
    optional    string    body    Specifies the number of days to retain the generated backup files.The value range is from 0 to 732.
    The value 0 indicates that the automated backup policy is disabled.
  --backup_policy.period
    optional    string    body    Specifies the backup cycle configuration. Data will be automatically backed up on the selected days every week.
    Value range: The value is a number separated by DBS case commas (,). The number indicates the week. The restrictions on the backup retention period are as follows:
    - This parameter is not transferred if its value is set to 0.
    - If you set the retention period to 1 to 6 days, data is automatically backed up each day of the week. Set the parameter value to 1,2,3,4,5,6,7.
    - If you set the retention period to 7 to 732 days, select at least one day of the week for the backup cycle. Example value: 1,2,3,4
  --backup_policy.start_time
    optional    string    body    Specifies the backup time window. Automated backups will be triggered during the backup time window. This parameter is mandatory if the automated backup policy is enabled. This parameter is not transferred if the automated backup policy is disabled.
    The value must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
    - The HH value must be 1 greater than the hh value.
    - The values of mm and MM must be the same and must be set to 00, 15, 30, or 45.
    Example value:
    - 08:15-09:15
    - 23:00-00:00
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS SetBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS SetBackupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_policy": {
      "enable_incremental_backup": true,
      "keep_days": "string",
      "period": "1,2,3,4",
      "start_time": "08:15-09:15"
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
hcloud DDS SetBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
