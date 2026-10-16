# ShowGaussMySqlBackupPolicy

This API is used to query an automated backup policy.

- Service: GaussDB (GaussDB)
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
    required    string    path    Instance ID, which is compliant with the UUID format.
```

## Examples

```bash
hcloud GaussDB ShowGaussMySqlBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backup_policy.keep_days
    integer    Backup retention days. Value: **1**-**732**
  backup_policy.start_time
    string    Backup time window. Automated backups will be triggered during the backup time window. 
    The value must be a valid value in the "hh:mm-HH:MM" format. The current time is in the UTC format.
  backup_policy.period
    string    Backup cycle. Data will be automatically backed up on the selected days every week.
    The value is a number separated by commas (,), indicating the days of the week.
  backup_policy.retention_num_backup_level1
    integer    Number of retained level-1 backups. This parameter is returned when the level-1 backup function is enabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_policy": {
    "keep_days": "7,",
    "period": "1,2",
    "retention_num_backup_level1": 1,
    "start_time": "19:00-20:00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
