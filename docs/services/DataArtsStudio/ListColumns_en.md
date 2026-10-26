# ListColumns

This API is used to obtain table fields in the data source.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/{{connection_id}}/datatables/{{table_id}}/columns`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connection_id
    required    string    path    Data connection ID
  --table_id
    required    string    path    Table ID
  --limit
    optional    string    query    Maximum number of data records
  --offset
    optional    string    query    Offset
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListColumns --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListColumns --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value",
    "table_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListColumns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  table_id
    string    Table ID
  total_count
    integer    Number of field records in the current table
  columns.[N].comment
    string    Comment
  columns.[N].column_name
    string    Column name
  columns.[N].column_type
    string    Column type
  columns.[N].seq_number
    integer    Field sequence
  columns.[N].primary
    boolean    Whether the field is a primary key
  columns.[N].partition_col
    boolean    Whether to split fields
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "columns": [
    {
      "column_name": "age",
      "column_type": "integer",
      "comment": "",
      "partition_col": false,
      "primary": false,
      "seq_number": 2
    },
    {
      "column_name": "address",
      "column_type": "character varying",
      "comment": "",
      "partition_col": false,
      "primary": false,
      "seq_number": 3
    },
    {
      "column_name": "phonenum",
      "column_type": "character varying",
      "comment": "",
      "partition_col": false,
      "primary": false,
      "seq_number": 4
    }
  ],
  "table_id": "NativeTable-9b18c0ad6ef5404caef4e6cbaccdae6f-postgres-dm_autotest-QQQQQQQstudents_infoweq",
  "total_count": 7
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
