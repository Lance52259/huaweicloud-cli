# UpdateGaussMySqlBackupPolicy

This API is used to configure an automated backup policy.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/policy/update`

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
  --backup_policy.keep_days
    required    integer    body    Retention days of backup files.
  --backup_policy.period
    required    string    body    Backup cycle. Data will be automatically backed up on the selected days every week.
    
    The value is a number separated by commas (,), indicating the days of the week.
    
    For example, **1,2,3,4** indicates that the backup period is Monday, Tuesday, Wednesday, and Thursday.
  --backup_policy.start_time
    required    string    body    Backup time window. Automated backups will be triggered during the backup time window. The value cannot be empty. It must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format. The **HH** value must be 1 greater than the **hh** value. The values of **mm** and **MM** must be the same and must be set to **00**. Example: **21:00-22:00**
  --backup_policy.retention_num_backup_level1
    optional    integer    body    Number of retained level-1 backups. The default value is **0**. This parameter is valid when the level-1 backup function is enabled. Value: **0** or **1**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB UpdateGaussMySqlBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB UpdateGaussMySqlBackupPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "backup_policy": {
      "keep_days": 0,
      "period": "string",
      "retention_num_backup_level1": 0,
      "start_time": "string"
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
hcloud GaussDB UpdateGaussMySqlBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status.
  instance_id
    string    Instance ID.
  instance_name
    string    Instance name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "ef25188419f941309882d2986b2210b9in07",
  "instance_name": "gauss-mysql",
  "status": "COMPLETED"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
