# ShowOffSiteBackupPolicy

This API is used to query information about a cross-region backup policy.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/backups/offsite-policy`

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
```

## Examples

```bash
hcloud RDS ShowOffSiteBackupPolicy --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_para": [
    {
      "backup_type": "auto",
      "destination_project_id": "0503fd7f7580d3262fc5c001170fbab9",
      "destination_region": "cn-guangzhou-1",
      "keep_days": 7
    },
    {
      "backup_type": "incremental",
      "destination_project_id": "0503fd7f7580d3262fc5c001170fbab9",
      "destination_region": "cn-guangzhou-1",
      "keep_days": 7
    }
  ]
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
