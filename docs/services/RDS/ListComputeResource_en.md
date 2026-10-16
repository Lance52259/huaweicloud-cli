# ListComputeResource

Query resource package details

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/resource-package`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --engine
    optional    string    query    Engine name: mysql, sqlserver, postgresql
  --limit
    optional    integer    query    Pagination size, default is 10
  --offset
    optional    integer    query    Pagination offset, default is 0
```

## Examples

```bash
hcloud RDS ListComputeResource --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resource_package_infos
    array    List of resource package information.
  resource_package_infos.engine_name
    string    Engine name.
  resource_package_infos.resource_id
    string    Resource package ID.
  resource_package_infos.status
    string    Resource package status.
  resource_package_infos.total_quota
    integer    Total quota.
  resource_package_infos.used_quota
    integer    Used quota.
  total
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resource_package_infos": [
    {
      "engine_name": "postgresql",
      "resource_id": "164e82d4a3af47eeb595dabaf73498a5cr03",
      "status": "normal",
      "total_quota": 500,
      "used_quota": 0
    }
  ],
  "total": 1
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
