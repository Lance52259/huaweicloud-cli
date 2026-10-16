# ListStorageTypes

This API is used to query the storage type of a specified DB engine version.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/storage-type/{{database_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --database_name
    required    string    path    DB engine. Its value can be any of the following and is case-insensitive:
     **MySQL**
     **PostgreSQL**
     **SQLServer**
     **MariaDB**
  --version_name
    required    string    query    DB version number
  --ha_mode
    optional    string    query    HA mode. Valid value:
     **single**
     **ha**
     **replica**
```

## Examples

1. Run `hcloud RDS ListStorageTypes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListStorageTypes --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "ha_mode": "value",
    "version_name": "value"
  }
}
```

```bash
hcloud RDS ListStorageTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dsspool_info": [
    {
      "az_name": "az1xahz",
      "dsspool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4df",
      "dsspool_status": "available",
      "dsspool_volume_type": "ULTRAHIGH",
      "free_capacity_gb": 150
    }
  ],
  "storage_type": [
    {
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "name": "COMMON"
    },
    {
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "name": "ULTRAHIGH"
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
