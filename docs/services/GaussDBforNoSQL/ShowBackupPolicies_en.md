# ShowBackupPolicies

This API is used to query an automated backup policy, including GeminiDB Cassandra databases and tables.

- Service: GaussDBforNoSQL (GaussDBforNoSQL)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/instances/{{instance_id}}/backups/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud GaussDBforNoSQL ShowBackupPolicies --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  backup_policy.keep_days
    integer    Number of days to retain the generated backup files.
  backup_policy.period
    string    Backup cycle configuration. Data will be automatically backed up on the selected days every week.
  backup_policy.start_time
    string    Backup time window. Automated backups will be triggered during the backup time window.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "backup_policy": {
    "keep_days": 7,
    "period": "1,2,4,5,6",
    "start_time": "19:00-20:00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
