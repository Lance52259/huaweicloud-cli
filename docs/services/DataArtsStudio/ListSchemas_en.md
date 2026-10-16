# ListSchemas

This API is used to obtain schemas.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/{{connection_id}}/schemas`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Data connection ID
  --database_name
    required    string    query    Database name
  --limit
    optional    string    query    Maximum number of data records
  --offset
    optional    string    query    Offset
```

## Examples

1. Run `hcloud DataArtsStudio ListSchemas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSchemas --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name": "value",
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud DataArtsStudio ListSchemas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Number of schemas connected to the current data connection
  dw_id
    string    Data connection ID
  database
    string    Database name
  schemas.[N].schema_name
    string    Schema
  schemas.[N].description
    string    Schema description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "database": "postgres",
  "dw_id": "9b18c0ad6ef5404caef4e6cbaccdae6f",
  "schemas": [
    {
      "description": "",
      "schema_name": "dm_autotest"
    },
    {
      "description": "",
      "schema_name": "dbadmin"
    },
    {
      "description": "gs_roach_stop_backup",
      "schema_name": "public"
    },
    {
      "description": "",
      "schema_name": "schame"
    },
    {
      "description": "",
      "schema_name": "utl_file"
    },
    {
      "description": "",
      "schema_name": "utl_raw"
    }
  ],
  "total_count": 6
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
