# ShowObjectMapping

This API is used to query the objects that can be mapped to the destination include databases, schemas, tables, and columns (in data processing).

- Service: DRS (DRS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/jobs/{{job_id}}/object-mappings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --db_name
    optional    string    body    Database name.
  --has_column_info
    optional    boolean    body    Whether there is mapping.
  --limit
    optional    integer    body    Number of items displayed on each page. The default value is 10. The value ranges from 1 to 1000.
  --offset
    optional    integer    body    Offset, which is the position where the query starts. The value must be no less than 0. Default value: **0**.
  --schema_name
    optional    string    body    Schema name.
  --table_name
    optional    string    body    Table name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowObjectMapping/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowObjectMapping/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "db_name": "value",
    "has_column_info": true,
    "limit": 1,
    "offset": 1,
    "schema_name": "value",
    "table_name": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowObjectMapping/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  object_mapping_list.[N].object_name
    string    Object name.
  object_mapping_list.[N].source_db_name
    string    Database name in the source database.
  object_mapping_list.[N].source_schema_name
    string    Schema name in the source database.
  object_mapping_list.[N].source_table_name
    string    Table name in the source database name.
  object_mapping_list.[N].target_db_name
    string    Database name in the destination database.
  object_mapping_list.[N].target_schema_name
    string    Schema name in the destination database.
  object_mapping_list.[N].target_table_name
    string    Table name in the destination database.
  object_mapping_list.[N].has_column_info
    boolean    Whether there is column mapping.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "object_mapping_list": [
    {
      "source_db_name": "yf",
      "source_table_name": "aaaa",
      "target_db_name": "yf",
      "target_table_name": "aaaa"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
