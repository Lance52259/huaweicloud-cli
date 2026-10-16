# SetOffSiteBackupPolicy

This API is used to set a cross-region backup policy.

- Service: RDS (RDS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/instances/{{instance_id}}/backups/offsite-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --policy_para.backup_type
    required    string    body    Backup type
     
     For Microsoft SQL Server, this parameter can only be set to **all**.
     
     Valid value:
     
     - **auto**: automated full backup
     - **incremental**: automated incremental backup
     - **all**: all backup types
     - MySQL: Enable automated full backup and automated incremental backup.
     - Microsoft SQL Server: Enable automated full backup, automated incremental backup, and manual backup.
  --policy_para.destination_project_id
    required    string    body    Target project ID for the cross-region backup policy
  --policy_para.destination_region
    required    string    body    Target region ID for the cross-region backup policy
  --policy_para.keep_days
    required    integer    body    Backup retention days
```

## Examples

1. Run `hcloud RDS SetOffSiteBackupPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS SetOffSiteBackupPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "policy_para": {
      "backup_type": "value",
      "destination_project_id": "value",
      "destination_region": "value",
      "keep_days": 1
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS SetOffSiteBackupPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resp": "successful"
}
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
