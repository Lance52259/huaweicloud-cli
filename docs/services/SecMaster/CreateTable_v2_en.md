# CreateTable

This API is used to create a table.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --category
    required    string    body    **Definition**
    Directory type.
    - **STREAMING** real-time stream
    - **INDEX**: index
    - **APPLICATION**: application
    - **TENANT_BUCKET**: tenant bucket
    - **LAKE**: data lake
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING**
    - INDEX
    - APPLICATION
    - TENANT_BUCKET
    - LAKE
    
    **Default Value**
    N/A
  --format
    required    string    body    **Definition**
    Table format.
    - **JSON**: JSON
    -**DEBEZIUM_JSON**: Debezium JSON
    - **CSV**: CSV
    - **PARQUET**: PARQUET
    - **ORC** ORC
    
    **Constraints**
    N/A
    **Range**
    - JSON
    - DEBEZIUM_JSON
    - CSV
    - PARQUET
    - ORC
    
    **Default Value**
    N/A
  --table_alias
    required    string    body    Table alias.
  --table_name
    required    string    body    Table name.
  --create_policy
    optional    string    body    **Definition**
    Creation policy.
    - **SYS_INIT_INDEX_APP_TBL**: system initialization index application table
    - **DEFAULT**: default
    
    **Constraints**
    N/A
    **Range**
    - SYS_INIT_INDEX_APP_TBL
    - DEFAULT
    
    **Default Value**
    N/A
  --data_classification
    optional    string    body    **Definition**
    Data classification.
    - **FACTUAL_DATA**: factual data
    - **DIMENSION_DATA**: dimension data
    
    **Constraints**
    N/A
    **Range**
    - FACTUAL_DATA
    - DIMENSION_DATA
    
    **Default Value**
    N/A
  --description
    optional    string    body    Table description.
  --description_en
    optional    string    body    Table description.
  --description_fr
    optional    string    body    Table description.
  --directory
    optional    string    body    Directory group.
  --directory_en
    optional    string    body    Directory group.
  --directory_fr
    optional    string    body    Directory group.
  --display_setting.columns.[N].column_alias
    optional    string    body    Table column alias.
  --display_setting.columns.[N].column_name
    optional    string    body    Table column name.
  --display_setting.columns.[N].display_by_default
    optional    boolean    body    Whether to use default display settings.
  --display_setting.format
    optional    string    body    **Definition**
    Table display settings.
    - **Table**: A table will be displayed.
    - **RAW**: Raw data will be displayed.
    
    **Constraints**
    N/A
    **Range**
    - TABLE
    - RAW
    
    **Default Value**
    N/A
  --schema.columns.[N].array
    optional    boolean    body    Array or not.
  --schema.columns.[N].column_data_type
    optional    string    body    **Definition**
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
  --schema.columns.[N].column_data_type_setting
    optional    string    body    Table column data type setting
  --schema.columns.[N].column_display_setting.display_description
    optional    string    body    Display description.
  --schema.columns.[N].column_display_setting.display_name
    optional    string    body    Display name.
  --schema.columns.[N].column_display_setting.group_name
    optional    string    body    Group name.
  --schema.columns.[N].column_display_setting.group_sequence_number
    optional    integer    body    Group sequence number.
  --schema.columns.[N].column_display_setting.intra_group_sequence_number
    optional    integer    body    Group sequence number.
  --schema.columns.[N].column_display_setting.mapping_required
    optional    boolean    body    Whether the mapping is mandatory.
  --schema.columns.[N].column_display_setting.value_qualified
    optional    string    body    Valid value.
  --schema.columns.[N].column_display_setting.value_type
    optional    string    body    Value type.
  --schema.columns.[N].column_name
    optional    string    body    Table column name.
  --schema.columns.[N].column_sequence_number
    optional    integer    body    Column No.
  --schema.columns.[N].column_type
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
  --schema.columns.[N].column_type_setting
    optional    string    body    Table column type settings.
  --schema.columns.[N].depth
    optional    integer    body    Depth.
  --schema.columns.[N].nullable
    optional    boolean    body    Empty or not.
  --schema.columns.[N].own_name
    optional    string    body    Name.
  --schema.columns.[N].parent_name
    optional    string    body    Parent-level name.
  --schema.partition.[N]
    optional    array<string>    body    Table partition element.
  --schema.primary_key.[N]
    optional    array<string>    body    Table primary key element name.
  --schema.time_filter
    optional    string    body    Table time filter column.
  --schema.watermark_column
    optional    string    body    Table watermark column element.
  --schema.watermark_interval
    optional    number    body    Table watermark delay interval.
  --storage_setting.application_data_class_id
    optional    string    body    Application data class ID.
  --storage_setting.application_index
    optional    string    body    Application index.
  --storage_setting.application_topic
    optional    string    body    Application theme.
  --storage_setting.index_replicas
    optional    integer    body    Number of index replicas.
  --storage_setting.index_shards
    optional    integer    body    Number of index shards.
  --storage_setting.index_storage_period
    optional    integer    body    Index storage period.
  --storage_setting.index_storage_size
    optional    integer    body    Index storage size.
  --storage_setting.lake_expiration_status
    optional    string    body    **Definition**
    Data lake expiration status.
    - **NOT_EXPIRED**: not expired
    - **EXPIRED_PROCESSING**: expired and being processed
    - **EXPIRED_SUCCESS**: expired and processed successfully
    - **EXPIRED_FAILURE**: expired but failed to be processed
    
    **Constraints**
    N/A
    **Range**
    - NOT_EXPIRED
    - EXPIRED_PROCESSING
    - EXPIRED_SUCCESS
    - EXPIRED_FAILURE
    
    **Default Value**
    N/A
  --storage_setting.lake_partition_setting
    optional    string    body    **Definition**
    Time unit.
    - **MINUTE10**: 10 minutes
    - **HOUR**
    - **DAY**
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    
    **Default Value**
    N/A
  --storage_setting.lake_storage_period
    optional    integer    body    Data lake storage period.
  --storage_setting.streaming_bandwidth
    optional    number    body    Streaming bandwidth (MB/s).
  --storage_setting.streaming_dataspace_id
    optional    string    body    Streaming data space ID.
  --storage_setting.streaming_partition
    optional    integer    body    Streaming partition.
  --storage_setting.streaming_retention_size
    optional    integer    body    Streaming capacity.
  --table_alias_en
    optional    string    body    Table alias.
  --table_alias_fr
    optional    string    body    Table alias.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateTable/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateTable/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "INDEX",
    "create_policy": "DEFAULT",
    "data_classification": "FACTUAL_DATA",
    "description": "string",
    "description_en": "string",
    "description_fr": "string",
    "directory": "Directory group.",
    "directory_en": "Directory group.",
    "directory_fr": "Directory group.",
    "display_setting": {
      "columns": [
        {
          "column_alias": "string",
          "column_name": "string",
          "display_by_default": true
        }
      ],
      "format": "TABLE"
    },
    "format": "JSON",
    "schema": {
      "columns": [
        {
          "array": true,
          "column_data_type": "ROW",
          "column_data_type_setting": "string",
          "column_display_setting": {
            "display_description": "string",
            "display_name": "string",
            "group_name": "string",
            "group_sequence_number": 0,
            "intra_group_sequence_number": 0,
            "mapping_required": true,
            "value_qualified": "string",
            "value_type": "string"
          },
          "column_name": "name",
          "column_sequence_number": 0,
          "column_type": "METADATA",
          "column_type_setting": "string",
          "depth": 0,
          "nullable": true,
          "own_name": "own_name",
          "parent_name": "parent_name"
        }
      ],
      "partition": [
        {}
      ],
      "primary_key": [
        {}
      ],
      "time_filter": "event_time",
      "watermark_column": "event_time",
      "watermark_interval": 0
    },
    "storage_setting": {
      "application_data_class_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "application_index": "index",
      "application_topic": "secmaster/dataobject/alert",
      "index_replicas": 1,
      "index_shards": 1,
      "index_storage_period": 8,
      "index_storage_size": 1,
      "lake_expiration_status": "NOT_EXPIRED",
      "lake_partition_setting": "DAY",
      "lake_storage_period": 30,
      "streaming_bandwidth": 0.1,
      "streaming_dataspace_id": "909494e3-558e-46b6-a9eb-07a8e18ca62f",
      "streaming_partition": 0,
      "streaming_retention_size": 0
    },
    "table_alias": "test112",
    "table_alias_en": "string",
    "table_alias_fr": "string",
    "table_name": "test11"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateTable/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Project ID.
  workspace_id
    string    Workspace ID.
  table_id
    string    UUID
  pipe_id
    string    UUID
  table_name
    string    Table name.
  table_alias
    string    Table alias.
  description
    string    Description.
  directory
    string    Directory group.
  category
    string    **Definition**
    Directory type.
    - **STREAMING** real-time stream
    - **INDEX**: index
    - **APPLICATION**: application
    - **TENANT_BUCKET**: tenant bucket
    - **LAKE**: data lake
    
    **Constraints**
    N/A
    **Range**
    - **STREAMING**
    - INDEX
    - APPLICATION
    - TENANT_BUCKET
    - LAKE
    
    **Default Value**
    N/A
  lock_status
    string    **Definition**
    Table lock status.
    - **LOCKED**: locked
    - **UNLOCKED**: unlocked
    
    **Constraints**
    N/A
    **Range**
    - LOCKED
    - UNLOCKED
    
    **Default Value**
    N/A
  process_status
    string    **Definition**
    Handling status.
    - **COMPLETED**: completed.
    - **CREATING**: being created
    - **UPDATING**: being updated
    - **DELETING**: being deleted
    - **TRUNCATING** being cleared
    - **UPGRADING**: being upgraded
    - **CREATE_FAILED**: creation failed
    - **UPDATE_FAILED**: update failed
    - **DELETE_FAILED**: deletion failed
    - **TRUNCATE_FAILED**: clearing failed
    - **UPGRADE_FAILED**: upgrade failed
    
    **Constraints**
    N/A
    **Range**
    - COMPLETED
    - CREATING
    - UPDATING
    - DELETING
    - TRUNCATING
    - UPGRADING      
    - CREATE_FAILED
    - UPDATE_FAILED
    - DELETE_FAILED
    - TRUNCATE_FAILED
    - UPGRADE_FAILED
    
    **Default Value**
    N/A
  process_error
    string    **Definition**
    Table processing error.
    - **NONE**
    - **MISSING_ASSOCIATIONS**: Association missing
    - **FAILED_INIT_STORAGE_RESOURCES_WHEN_CREATING**: failed to initialize storage resources during creation
    - **FAILED_INIT_FLINK_RESOURCES_WHEN_CREATING**: failed to initialize Flink resources during creation
    - **FAILED_DELETE_FLINK_RESOURCES_WHEN_DELETING**: failed to delete Flink resources during deletion
    - **FAILED_DELETE_STORAGE_RESOURCES_WHEN_DELETING**: failed to delete storage resources during deletion
    - **FAILED_DELETE_ALL_RESOURCES_WHEN_DELETING**: failed to delete all resources during deletion
    - **FAILED_UPDATE_STORAGE_SETTING**: failed to update the storage configuration
    - **FAILED_UPDATE_FLINK_SCHEMA**: failed to update the Flink schema
    - **FAILED_UPDATE_STORAGE_SCHEMA**: failed to update the storage schema
    - **FAILED_TO_APPLY_RESOURCE**: failed to apply the resource
    - **FAILED_TO_UPGRADE_RESOURCE_MODEL**: failed to upgrade the resource model
    
    **Constraints**
    N/A
    **Range**
    - NONE
    - MISSING_ASSOCIATIONS
    - FAILED_INIT_STORAGE_RESOURCES_WHEN_CREATING
    - FAILED_INIT_FLINK_RESOURCES_WHEN_CREATING
    - FAILED_DELETE_FLINK_RESOURCES_WHEN_DELETING
    - FAILED_DELETE_STORAGE_RESOURCES_WHEN_DELETING
    - FAILED_DELETE_ALL_RESOURCES_WHEN_DELETING
    - FAILED_UPDATE_STORAGE_SETTING
    - FAILED_UPDATE_FLINK_SCHEMA
    - FAILED_UPDATE_STORAGE_SCHEMA
    - FAILED_TO_APPLY_RESOURCE
    - FAILED_TO_UPGRADE_RESOURCE_MODEL
    
    **Default Value**
    N/A
  format
    string    **Definition**
    Table format.
    - **JSON**: JSON
    -**DEBEZIUM_JSON**: Debezium JSON
    - **CSV**: CSV
    - **PARQUET**: PARQUET
    - **ORC** ORC
    
    **Constraints**
    N/A
    **Range**
    - JSON
    - DEBEZIUM_JSON
    - CSV
    - PARQUET
    - ORC
    
    **Default Value**
    N/A
  rw_type
    string    **Definition**
    Table read/write type.
    - **READ_ONLY**: read-only
    - **READ_WRITE**: read and write
    - **WRITE_ONLY**: write-only
    
    **Constraints**
    N/A
    **Range**
    - READ_ONLY
    - READ_WRITE
    - WRITE_ONLY
    
    **Default Value**
    N/A
  owner_type
    string    **Definition**
    Owner type.
    - **SYSTEM**: system
    - **USER**: user
    - **SYSTEM_ALLOWED_DELETE**: can be deleted by the system
    - **USER_ALLOWED_DELETE**: can be deleted by the user
    
    **Constraints**
    N/A
    **Range**
    - SYSTEM
    - USER
    - SYSTEM_ALLOWED_DELETE
    - USER_ALLOWED_DELETE
    
    **Default Value**
    N/A
  data_layering
    string    **Definition**
    Data layers.
    - **ODS**: operation data storage layer
    - **DWS**: data warehouse service layer
    - **ADS**: application data service layer
    
    **Constraints**
    N/A
    **Range**
    - ODS
    - DWS
    - ADS
    
    **Default Value**
    N/A
  data_classification
    string    **Definition**
    Data classification.
    - **FACTUAL_DATA**: factual data
    - **DIMENSION_DATA**: dimension data
    
    **Constraints**
    N/A
    **Range**
    - FACTUAL_DATA
    - DIMENSION_DATA
    
    **Default Value**
    N/A
  schema.columns.[N].column_name
    string    Table column name.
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
    string    Table column type settings.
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
    string    Table column data type setting
  schema.columns.[N].nullable
    boolean    Empty or not.
  schema.columns.[N].array
    boolean    Array or not.
  schema.columns.[N].depth
    integer    Depth.
  schema.columns.[N].parent_name
    string    Parent-level name.
  schema.columns.[N].own_name
    string    Name.
  schema.columns.[N].column_display_setting.mapping_required
    boolean    Whether the mapping is mandatory.
  schema.columns.[N].column_display_setting.group_sequence_number
    integer    Group sequence number.
  schema.columns.[N].column_display_setting.intra_group_sequence_number
    integer    Group sequence number.
  schema.columns.[N].column_display_setting.value_type
    string    Value type.
  schema.columns.[N].column_display_setting.value_qualified
    string    Valid value.
  schema.columns.[N].column_display_setting.display_name
    string    Display name.
  schema.columns.[N].column_display_setting.display_description
    string    Display description.
  schema.columns.[N].column_display_setting.group_name
    string    Group name.
  schema.columns.[N].column_sequence_number
    integer    Column No.
  schema.primary_key.[N]
    array<string>    Table primary key element name.
  schema.partition.[N]
    array<string>    Table partition element.
  schema.watermark_column
    string    Table watermark column element.
  schema.watermark_interval
    number    Table watermark delay interval.
  schema.time_filter
    string    Table time filter column.
  storage_setting.application_index
    string    Application index.
  storage_setting.application_topic
    string    Application theme.
  storage_setting.application_data_class_id
    string    Application data class ID.
  storage_setting.streaming_bandwidth
    number    Streaming bandwidth (MB/s).
  storage_setting.streaming_partition
    integer    Streaming partition.
  storage_setting.streaming_retention_size
    integer    Streaming capacity.
  storage_setting.streaming_dataspace_id
    string    Streaming data space ID.
  storage_setting.index_storage_period
    integer    Index storage period.
  storage_setting.index_storage_size
    integer    Index storage size.
  storage_setting.index_shards
    integer    Number of index shards.
  storage_setting.index_replicas
    integer    Number of index replicas.
  storage_setting.lake_storage_period
    integer    Data lake storage period.
  storage_setting.lake_partition_setting
    string    **Definition**
    Time unit.
    - **MINUTE10**: 10 minutes
    - **HOUR**
    - **DAY**
    
    **Constraints**
    N/A
    **Range**
    - **MINUTE**
    - **HOUR**
    - **DAY**
    
    **Default Value**
    N/A
  storage_setting.lake_expiration_status
    string    **Definition**
    Data lake expiration status.
    - **NOT_EXPIRED**: not expired
    - **EXPIRED_PROCESSING**: expired and being processed
    - **EXPIRED_SUCCESS**: expired and processed successfully
    - **EXPIRED_FAILURE**: expired but failed to be processed
    
    **Constraints**
    N/A
    **Range**
    - NOT_EXPIRED
    - EXPIRED_PROCESSING
    - EXPIRED_SUCCESS
    - EXPIRED_FAILURE
    
    **Default Value**
    N/A
  display_setting.columns.[N].column_name
    string    Table column name.
  display_setting.columns.[N].column_alias
    string    Table column alias.
  display_setting.columns.[N].display_by_default
    boolean    Whether to use default display settings.
  display_setting.format
    string    **Definition**
    Table display settings.
    - **Table**: A table will be displayed.
    - **RAW**: Raw data will be displayed.
    
    **Constraints**
    N/A
    **Range**
    - TABLE
    - RAW
    
    **Default Value**
    N/A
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
  "category": "INDEX",
  "create_time": 1768534974989,
  "data_classification": "FACTUAL_DATA",
  "data_layering": "ODS",
  "delete_time": 0,
  "description": "",
  "directory": "",
  "display_setting": {
    "columns": [
      {
        "column_alias": "",
        "column_name": "test_int",
        "display_by_default": true
      },
      {
        "column_alias": "",
        "column_name": "test_time",
        "display_by_default": true
      }
    ],
    "format": "TABLE"
  },
  "format": "JSON",
  "owner_type": "USER",
  "process_status": "CREATING",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "rw_type": "READ_WRITE",
  "schema": {
    "columns": [
      {
        "array": false,
        "column_data_type": "INT",
        "column_data_type_setting": "",
        "column_name": "test_int",
        "column_sequence_number": 0,
        "column_type": "PHYSICAL",
        "column_type_setting": "",
        "depth": 0,
        "nullable": true,
        "own_name": "test_int",
        "parent_name": ""
      },
      {
        "array": false,
        "column_data_type": "TIMESTAMP",
        "column_data_type_setting": "3",
        "column_name": "test_time",
        "column_sequence_number": 0,
        "column_type": "PHYSICAL",
        "column_type_setting": "",
        "depth": 0,
        "nullable": false,
        "own_name": "test_time",
        "parent_name": ""
      }
    ],
    "partition": [],
    "primary_key": [],
    "time_filter": "test_time",
    "watermark_column": "test_time",
    "watermark_interval": 5
  },
  "storage_setting": {
    "index_replicas": 1,
    "index_shards": 1,
    "index_storage_period": 3,
    "index_storage_size": 100
  },
  "table_alias": "test_alias_2",
  "table_id": "ff5b2a6f-4e21-4d57-b104-ce9e23822e62",
  "table_name": "i_test_table",
  "update_time": 1768534974989,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
