# ListDatabaseSchemas

This API is used to query details about database schemas of a specified DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/schemas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --db_name
    required    string    query    Database name.
  --limit
    optional    integer    query    Number of records displayed on each page. Value range: **1** to **100**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to **0**.
```

## Examples

1. Run `hcloud GaussDBforopenGauss ListDatabaseSchemas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListDatabaseSchemas --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDBforopenGauss ListDatabaseSchemas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  database_schemas.[N].schema_name
    string    Schema name.
  database_schemas.[N].owner
    string    Schema owner.
  total_count
    integer    Total number of database schemas.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database_schemas": [
    {
      "owner": "root",
      "schema_name": "rds-test"
    },
    {
      "owner": "root",
      "schema_name": "testdb1"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
