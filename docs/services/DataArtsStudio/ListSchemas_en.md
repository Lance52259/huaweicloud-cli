# ListSchemas

This API is used to obtain schemas.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/{{connection_id}}/schemas`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSchemas --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSchemas --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSchemas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
