# UpdatePipeSchema

This API is used to update the pipeline structure.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}/schema`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipe_id
    required    string    path    Pipeline ID.
  --workspace_id
    required    string    path    Workspace ID.
  --columns.[N].column_data_type
    required    string    body    **Definition**
    Column data type.
    - **ROW**: row type
    - **MAP_STRING**: string mapping type
    - **MAP_DECIMAL**: decimal mapping type
    - **TINYINT**: tiny integer
    - **SMALLINT**: small integer
    - **INT**: integer
    - **BIGINT**: long integer
    - **DECIMAL**: decimal data type
    - **FLOAT**: single-precision floating point
    - **DOUBLE**: double-precision floating point
    - **CHAR**: fixed-length string
    - **VARCHAR**: variable-length string
    - **STRING**: string type
    - **KEYWORD**: keyword type
    - **BOOLEAN**: boolean type
    - **DATE**: date type
    - **TIME**: time type
    - **TIMESTAMP**: timestamp type
    - **TIMESTAMP_LTZ**: local timestamp type
    
    **Constraints**
    N/A
    **Range**
    - ROW
    - MAP_STRING
    - MAP_DECIMAL
    - TINYINT
    - SMALLINT
    - INT
    - BIGINT
    - DECIMAL
    - FLOAT
    - DOUBLE
    - CHAR
    - VARCHAR
    - STRING
    - KEYWORD
    - BOOLEAN
    - DATE
    - TIME
    - TIMESTAMP
    - TIMESTAMP_LTZ
    
    **Default Value**
    N/A
  --columns.[N].column_name
    required    string    body    Table column name.
  --time_filter
    required    string    body    Pipeline filtering column.
  --columns.[N].array
    optional    boolean    body    Array or not.
  --columns.[N].column_data_type_setting
    optional    string    body    Column data type settings.
  --columns.[N].column_type
    optional    string    body    **Definition**
    Column field type.
    - **PHYSICAL**: physical field
    - **METADATA**: metadata field
    - **VIRTUAL_METADATA**: virtual metadata field
    - **COMPUTED**: computation field
    
    **Constraints**
    N/A
    **Range**
    - PHYSICAL
    - METADATA
    - VIRTUAL_METADATA
    - COMPUTED
    
    **Default Value**
    N/A
  --columns.[N].column_type_setting
    optional    string    body    Column type settings.
  --columns.[N].default_value
    optional    string    body    Default value of a column.
  --columns.[N].depth
    optional    integer    body    Column depth.
  --columns.[N].nullable
    optional    boolean    body    Whether a column can be empty.
  --columns.[N].own_name
    optional    string    body    Column name.
  --columns.[N].parent_name
    optional    string    body    Column name.
  --watermark_column
    optional    string    body    Pipeline watermark column.
  --watermark_interval
    optional    number    body    Pipeline watermark interval.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdatePipeSchema/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdatePipeSchema/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "columns": [
      {
        "array": false,
        "column_data_type": "INTEGER",
        "column_data_type_setting": "10,3",
        "column_name": "name",
        "column_type": "PHYSICAL",
        "column_type_setting": "string",
        "default_value": "0",
        "depth": 0,
        "nullable": true,
        "own_name": "own_name",
        "parent_name": "parent_name"
      }
    ],
    "time_filter": "event_time",
    "watermark_column": "event_time",
    "watermark_interval": 0
  },
  "path": {
    "pipe_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster UpdatePipeSchema/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  columns.[N].column_name
    string    Table column name.
  columns.[N].column_data_type
    string    **Definition**
    Column data type.
    - **ROW**: row type
    - **MAP_STRING**: string mapping type
    - **MAP_DECIMAL**: decimal mapping type
    - **TINYINT**: tiny integer
    - **SMALLINT**: small integer
    - **INT**: integer
    - **BIGINT**: long integer
    - **DECIMAL**: decimal data type
    - **FLOAT**: single-precision floating point
    - **DOUBLE**: double-precision floating point
    - **CHAR**: fixed-length string
    - **VARCHAR**: variable-length string
    - **STRING**: string type
    - **KEYWORD**: keyword type
    - **BOOLEAN**: boolean type
    - **DATE**: date type
    - **TIME**: time type
    - **TIMESTAMP**: timestamp type
    - **TIMESTAMP_LTZ**: local timestamp type
    
    **Constraints**
    N/A
    **Range**
    - ROW
    - MAP_STRING
    - MAP_DECIMAL
    - TINYINT
    - SMALLINT
    - INT
    - BIGINT
    - DECIMAL
    - FLOAT
    - DOUBLE
    - CHAR
    - VARCHAR
    - STRING
    - KEYWORD
    - BOOLEAN
    - DATE
    - TIME
    - TIMESTAMP
    - TIMESTAMP_LTZ
    
    **Default Value**
    N/A
  columns.[N].column_data_type_setting
    string    Column data type settings.
  columns.[N].column_type
    string    **Definition**
    Column field type.
    - **PHYSICAL**: physical field
    - **METADATA**: metadata field
    - **VIRTUAL_METADATA**: virtual metadata field
    - **COMPUTED**: computation field
    
    **Constraints**
    N/A
    **Range**
    - PHYSICAL
    - METADATA
    - VIRTUAL_METADATA
    - COMPUTED
    
    **Default Value**
    N/A
  columns.[N].column_type_setting
    string    Column type settings.
  columns.[N].default_value
    string    Default value of a column.
  columns.[N].nullable
    boolean    Whether a column can be empty.
  columns.[N].array
    boolean    Array or not.
  columns.[N].depth
    integer    Column depth.
  columns.[N].parent_name
    string    Column name.
  columns.[N].own_name
    string    Column name.
  watermark_column
    string    Pipeline watermark column.
  watermark_interval
    number    Pipeline watermark interval.
  time_filter
    string    Pipeline filtering column.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "columns": [
    {
      "array": false,
      "column_data_type": "TIMESTAMP",
      "column_data_type_setting": "3",
      "column_name": "ctime",
      "column_type": "PHYSICAL",
      "column_type_setting": "",
      "depth": 0,
      "nullable": true,
      "own_name": "ctime",
      "parent_name": ""
    },
    {
      "array": false,
      "column_data_type": "INT",
      "column_data_type_setting": "",
      "column_name": "age",
      "column_type": "PHYSICAL",
      "column_type_setting": "",
      "depth": 0,
      "nullable": true,
      "own_name": "age",
      "parent_name": ""
    }
  ],
  "time_filter": "ctime",
  "watermark_column": "ctime",
  "watermark_interval": 5
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
