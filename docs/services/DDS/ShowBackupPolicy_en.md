# ShowBackupPolicy

This API is used to query an automated backup policy.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
```

## Examples

```bash
hcloud DDS ShowBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  backup_policy.keep_days
    integer    Indicates the backup policy object, including the backup retention period (days) and start time.
  backup_policy.start_time
    string    Indicates the backup time window. Automated backups will be triggered during the backup time window.
  backup_policy.period
    string    Indicates the backup cycle configuration. Data will be automatically backed up on the selected days every week.
  backup_policy.enable_incremental_backup
    boolean    Whether to enable incremental backup. true: The incremental backup policy is enabled. false: The incremental backup policy is disabled.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_policy": {
    "enable_incremental_backup": true,
    "keep_days": 7,
    "period": "1,2,4,5,6",
    "start_time": "19:00-20:00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
