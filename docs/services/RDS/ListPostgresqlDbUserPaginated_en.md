# ListPostgresqlDbUserPaginated

This API is used to query details about database users for a specified DB instance.


- Service: RDS (RDS)
- API Version: v3
- Request: `GET 02 /v3/{{project_id}}/instances/{{instance_id}}/db_user/detail`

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
  --limit
    required    integer    query    Number of records on each page. The value range is from 1 (inclusive) to 100 (inclusive).
  --page
    required    integer    query    Page number. The value starts from **1**.
```

## Examples

1. Run `hcloud RDS ListPostgresqlDbUserPaginated --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListPostgresqlDbUserPaginated --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "page": 1
  }
}
```

```bash
hcloud RDS ListPostgresqlDbUserPaginated --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 2,
  "users": [
    {
      "attributes": {
        "rolbypassrls": false,
        "rolcanlogin": true,
        "rolconnlimit": -1,
        "rolcreatedb": true,
        "rolcreaterole": true,
        "rolinherit": true,
        "rolreplication": true,
        "rolsuper": false
      },
      "comment": "comment",
      "memberof": [
        "pg_monitor",
        "pg_read_all_stats",
        "pg_stat_scan_tables"
      ],
      "name": "rds"
    },
    {
      "attributes": {
        "rolbypassrls": false,
        "rolcanlogin": true,
        "rolconnlimit": -1,
        "rolcreatedb": true,
        "rolcreaterole": true,
        "rolinherit": true,
        "rolreplication": true,
        "rolsuper": false
      },
      "comment": "comment",
      "memberof": [
        "pg_monitor",
        "pg_read_all_stats",
        "pg_stat_scan_tables"
      ],
      "name": "rds001"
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
