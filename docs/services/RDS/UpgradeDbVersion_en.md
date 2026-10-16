# UpgradeDbVersion

This API is used to upgrade a minor version of a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/action/db-upgrade`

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
  --delay
    optional    boolean    body    Whether to delay the upgrade until the maintenance window.
     Value range:
     - **true**: Delay the upgrade. The instance will be upgraded during the specified maintenance window.
     - **false**: Upgrade the instance immediately (default value).
```

## Examples

```bash
hcloud RDS UpgradeDbVersion --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "e7a7535b-eb9b-45ac-a83a-020dc5016d94"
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
