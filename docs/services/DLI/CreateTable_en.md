# CreateTable

This API is used to create a table.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/databases/{{database_name}}/tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --database_name
    required    string    path    Name of the database where the new table resides.
  --columns.[N].column_name
    required    string    body    Name of a column.
  --columns.[N].type
    required    string    body    Data type of a column.
  --data_location
    required    string    body    Data storage location. VIEW views, OBS tables, and DLI tables are available.
  --table_name
    required    string    body    Name of the table to be added.
  --columns.[N].description
    optional    string    body    Description of a column.
  --columns.[N].is_partition_column
    optional    boolean    body    Whether the column is a partition column. The value true indicates a partition column, and the value false indicates a non-partition column. The default value is false.
  --data_path
    optional    string    body    This parameter is mandatory for an OBS table. Storage path of data in the new OBS table, which must be a path on OBS and must begin with s3a.
  --data_type
    optional    string    body    This parameter is mandatory for an OBS table. Type of the data to be added to the OBS table. The options are as follows: Parquet, ORC, CSV, JSON, Carbon, and Avro.
  --date_format
    optional    string    body    This parameter is optional for an OBS table. User-defined date type. The default format is yyyy-MM-dd. Only data in CSV and JSON files has this attribute.
  --delimiter
    optional    string    body    This parameter is optional for an OBS table. User-defined data delimiter. Only data in CSV files has this attribute.
  --description
    optional    string    body    Descriptive information about the table to be added.
  --escape_char
    optional    string    body    This parameter is optional for an OBS table. User-defined escape character. The default value is \\. Only data in CSV files has this attribute.
  --quote_char
    optional    string    body    This parameter is optional for an OBS table. User-defined reference character. Double quotation marks ("\") are used by default. Only data in CSV files has this attribute.
  --select_statement
    optional    string    body    This parameter is mandatory for the VIEW view. Data selection statement for creating a view. The table in the statement must be in the format of Table=Database name.Table name.
  --tags.[N].key
    optional    string    body    Key
  --tags.[N].value
    optional    string    body    Value
  --timestamp_format
    optional    string    body    This parameter is optional for an OBS table. User-defined time type. The yyyy-MM-dd HH:mm:ss format is used by default. Only data in CSV and JSON files has this attribute.
  --with_column_header
    optional    boolean    body    This parameter is optional for an OBS table. Whether the OBS table data contains the table header. Only data in CSV files has this attribute.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DLI CreateTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI CreateTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "columns": [
      {
        "column_name": "column1",
        "description": "test",
        "is_partition_column": true,
        "type": "string"
      }
    ],
    "data_location": "OBS",
    "data_path": "s3a://obs/path1",
    "data_type": "csv",
    "date_format": "yyyy/MM/dd",
    "delimiter": ",",
    "description": "test",
    "escape_char": "\\\\",
    "quote_char": "\\\"",
    "select_statement": "select * from tb1.db1",
    "table_name": "tb1",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "timestamp_format": "yyyy/MM/dd hh:mm:ss",
    "with_column_header": true
  },
  "path": {
    "database_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DLI CreateTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  is_success
    boolean    Whether the request is executed. Value true indicates that the request is successfully executed.
  message
    string    System prompt. If execution succeeds, the message may be left blank.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "is_success": true,
  "message": "message"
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
