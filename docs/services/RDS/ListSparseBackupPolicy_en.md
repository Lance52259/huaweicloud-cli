# ListSparseBackupPolicy

Query sparse backup policies

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/sparse-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    instance ID
```

## Examples

```bash
hcloud RDS ListSparseBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  policies
    array    Backup policy set
  policies.id
    string    Definition
    
    Backup policy ID.
    
    Range
    
    N/A
  policies.keep_days
    integer    Definition
    
    Backup retention days.
    
    Range
    
    1–3660
  policies.period
    string    Definition
    
    Backup cycle.
    
    Range
    
    The value is a cron expression in the format of "day month week" in the UTC time zone.
    The day can be a number ranging from 1 to 31, the special character * (indicating any value), or the special character L (indicating the last day). You can enter multiple values ranging from 1 to 31 or L and separate them with commas (,).
    The month can be a number ranging from 1 to 12 or the special character * (indicating any value).
    The week can be a number ranging from 1 to 7 (1 indicates Monday, 2 indicates Tuesday, and so on) or the special character * (indicating any value). You can enter multiple values ranging from 1 to 7 and separate them with commas (,).
  policies.start_time
    string    Definition
    
    Full backup time window. Automated backups will be triggered during the backup time window.
    
    Range
    
    The value is in the format of hh:mm-HH:MM (UTC time).
    The value of HH is 1 greater than that of hh.
    The values of mm and MM must be the same and must be set to 00.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policies": [
    {
      "id": "58224169-73f0-466f-99e9-5760ed7ace7e",
      "keep_days": 7,
      "period": "* * 1,2,3,4,5,6,7",
      "start_time": "08:15-09:15"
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
