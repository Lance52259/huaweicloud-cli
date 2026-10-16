# ShowTable

This API is used to describe metadata information in the specified table.

- Service: DLI (DLI)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/databases/{{database_name}}/tables/{{table_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    path    Name of the database where the target table resides.
  --table_name
    required    string    path    Name of the target table.
```

## Examples

```bash
hcloud DLI ShowTable --cli-profile=profileName --project_id=value --database_name=value --table_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  column_count
    integer    Total number of table columns.
  columns
    array    Column information of a table, including the column name, type, and description.
  columns.column_name
    string    Name of a column.
  columns.description
    string    Description of a column.
  columns.is_partition_column
    boolean    Whether the column is a partition column. The value true indicates a partition column, and the value false indicates a non-partition column. The default value is false.
  columns.type
    string    Data type of a column.
  create_table_sql
    string    Statement for creating a table.
  data_location
    string    Data storage path, which starts with s3a.
  data_type
    string    Data type, including CSV, Parquet, ORC, JSON, Carbon, and Avro.
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
  storage_properties
    array    Storage attribute. The value is in the key/value format and contains the delimiter, escape, quote, header, dateformat and timestampformat parameters.
  table_comment
    string    Table comment.
  table_type
    string    Table type. The options are MANAGED, EXTERNAL, and VIEW.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "column_count": 3,
  "columns": [
    {
      "column_name": "column1",
      "description": "test",
      "is_partition_column": true,
      "type": "string"
    }
  ],
  "create_table_sql": "string",
  "data_location": "s3a://uquery/test.csv",
  "data_type": "csv",
  "is_success": true,
  "message": "message",
  "storage_properties": [
    {}
  ],
  "table_comment": "string",
  "table_type": "MANAGED"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
