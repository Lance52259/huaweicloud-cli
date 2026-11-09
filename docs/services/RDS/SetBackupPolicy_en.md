# SetBackupPolicy

This API is used to configure an automated backup policy.

- Service: RDS (RDS)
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
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --backup_policy.keep_days
    required    integer    body    Backup retention days
     
     The value range is from 1 to 732. To extend the retention period, contact customer service. Automated backups can be retained for up to 10 years.
  --backup_policy.period
    optional    string    body    Backup cycle. Data will be automatically backed up on the selected days every week. This parameter is mandatory except that the automated backup policy is disabled.
     
     Value range: The value is a number separated by commas (,), indicating the days of the week.
  --backup_policy.start_time
    optional    string    body    Backup time window. Automated backups will be triggered during the backup time window. This parameter is mandatory except that the automated backup policy is disabled.
     
     The value must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
     
     - The **HH** value must be 1 greater than the **hh** value.
     - The values of **mm** and **MM** must be the same and must be set to any of the following: **00**, **15**, **30**, or **45**.
  --reserve_backups
    optional    boolean    body    This parameter is valid only when the backup policy is disabled.
     
     - **true** (default value): indicates that automated and differential backups are retained.
     - **false**: indicates that the existing automated and differential backups are deleted when the backup policy is disabled.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS SetBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetBackupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_policy": {
      "keep_days": 1,
      "period": "1,2,3,4",
      "start_time": "08:15-09:15"
    },
    "reserve_backups": true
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
hcloud RDS SetBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
