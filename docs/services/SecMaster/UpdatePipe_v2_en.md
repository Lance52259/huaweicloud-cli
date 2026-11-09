# UpdatePipe

This API is used to update a pipeline.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}`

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
  --category
    optional    string    body    **Definition**
    Pipeline directory.
    - **STREAMING_TO_INDEX**: writing data to indexes in streams
    - **STREAMING_TO_LAKE**: writing data to data lakes in streams
    - **STREAMING_TO_INDEX_LAKE**: writing data to indexes and data lakes in streams
    - **STREAMING**: transmitting data in streams
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING_TO_INDEX**
    - **STREAMING_TO_LAKE**
    - **STREAMING_TO_INDEX_LAKE**
    - **STREAMING**
    
    **Default Value**
    N/A
  --description
    optional    string    body    Pipeline description.
  --directory
    optional    string    body    Directory group.
  --pipe_alias
    optional    string    body    Pipeline alias.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster UpdatePipe/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster UpdatePipe/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "STREAMING_TO_INDEX",
    "description": "Pipe description",
    "directory": "Directory group of HSS alert rules.",
    "pipe_alias": "pipe_alias"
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
hcloud SecMaster UpdatePipe/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Project ID.
  workspace_id
    string    UUID
  pipe_id
    string    UUID
  pipe_name
    string    Pipeline name.
  pipe_alias
    string    Pipeline alias.
  category
    string    **Definition**
    Pipeline directory.
    - **STREAMING_TO_INDEX**: writing data to indexes in streams
    - **STREAMING_TO_LAKE**: writing data to data lakes in streams
    - **STREAMING_TO_INDEX_LAKE**: writing data to indexes and data lakes in streams
    - **STREAMING**: transmitting data in streams
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING_TO_INDEX**
    - **STREAMING_TO_LAKE**
    - **STREAMING_TO_INDEX_LAKE**
    - **STREAMING**
    
    **Default Value**
    N/A
  directory
    string    Directory group.
  description
    string    Pipeline description.
  process_status
    string    **Definition**
    Job processing status.
    - **COMPLETED**: completed.
    - **CREATING**: being created
    - **UPDATING**: being updated
    - **DELETING**: being deleted
    - **UPDATING_FAILED**: update failed
    - **DELETING_FAILED**: deletion failed
    
    **Constraints**
    N/A
    **Range**
    - COMPLETED
    - CREATING
    - UPDATING
    - DELETING
    - UPDATING_FAILED
    - DELETING_FAILED
    
    **Default Value**
    N/A
  process_error
    string    **Definition**
    Pipeline processing error.
    - **NONE**
    
    **Constraints**
    N/A
    **Range**
    - NONE
    
    **Default Value**
    N/A
  owner_type
    string    **Definition**
    Pipeline owner type.
    - **SYSTEM**: system
    - **USER**: user
    - **CLOUD_LOG**: cloud logs
    
    **Constraints**
    N/A
    **Range**
    - SYSTEM
    - USER
    - CLOUD_LOG
    
    **Default Value**
    N/A
  resources.[N].pipe_resource_type
    object    Pipeline resource.
  schema.columns.[N].column_name
    string    Table column name.
  schema.columns.[N].column_data_type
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
  schema.columns.[N].column_data_type_setting
    string    Column data type settings.
  schema.columns.[N].column_type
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
  schema.columns.[N].column_type_setting
    string    Column type settings.
  schema.columns.[N].default_value
    string    Default value of a column.
  schema.columns.[N].nullable
    boolean    Whether a column can be empty.
  schema.columns.[N].array
    boolean    Array or not.
  schema.columns.[N].depth
    integer    Column depth.
  schema.columns.[N].parent_name
    string    Column name.
  schema.columns.[N].own_name
    string    Column name.
  schema.watermark_column
    string    Pipeline watermark column.
  schema.watermark_interval
    number    Pipeline watermark interval.
  schema.time_filter
    string    Pipeline filtering column.
  create_time
    integer    Timestamp, in ms.
  update_time
    integer    Timestamp, in ms.
  delete_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "STREAMING_TO_INDEX",
  "create_time": 1754998254580,
  "delete_time": 0,
  "description": "test",
  "directory": "",
  "owner_type": "USER",
  "pipe_alias": "test",
  "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
  "pipe_name": "cp1_0812",
  "process_error": "NONE",
  "process_status": "COMPLETED",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "resources": [],
  "schema": {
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
  },
  "update_time": 1768383374003,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
