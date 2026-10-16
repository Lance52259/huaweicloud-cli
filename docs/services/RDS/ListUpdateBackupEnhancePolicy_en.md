# ListUpdateBackupEnhancePolicy

list backup enhance policies

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/enhance-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    instance id
  --time_zone
    optional    string    query    time zone, plus08 e.g.
```

## Examples

```bash
hcloud RDS ListUpdateBackupEnhancePolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  begin_time
    string    start time of backup
  end_time
    string    end time of backup
  frequency
    string    frequency of backup (minute)
  manual_backup_retention_days
    string    retention days of manual backup
  policies
    array    policies of backup
  policies.period
    string    crontab of backup period
  policies.retention_days
    integer    retention days
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "begin_time": "17:00:00",
  "end_time": "18:00:00",
  "frequency": 60,
  "manual_backup_retention_days": "string",
  "policies": [
    {
      "period": "* * 1,2,3,4,5,6,7",
      "retention_days": 7
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
