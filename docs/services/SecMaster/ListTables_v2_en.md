# ListTables

This API is used to query the table list.

- Service: SecMaster (SecMaster)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables`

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
    optional    string    query    **Definition**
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
  --exists
    optional    boolean    query    Exist or not.
  --limit
    optional    integer    query    **Definition**
    Data query limit.
    **Range**
    0-1000
    **Default Value**
    N/A
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Range**
    0-1000000
    **Default Value**
    0
  --sort_dir
    optional    string    query    Sorting order. The value can be **ASC** or **DESC**.
  --sort_key
    optional    string    query    Sorting by attribute.
  --table_alias
    optional    string    query    Table alias.
  --table_id
    optional    string    query    Table ID.
  --table_name
    optional    string    query    Table name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListTables/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListTables/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "category": "value",
    "exists": true,
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "table_alias": "value",
    "table_id": "value",
    "table_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListTables/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Tables.
  records.[N].project_id
    string    Project ID.
  records.[N].workspace_id
    string    Workspace ID.
  records.[N].table_id
    string    UUID
  records.[N].pipe_id
    string    UUID
  records.[N].table_name
    string    Table name.
  records.[N].table_alias
    string    Table alias.
  records.[N].description
    string    Description.
  records.[N].directory
    string    Directory group.
  records.[N].category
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
  records.[N].lock_status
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
  records.[N].process_status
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
  records.[N].process_error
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
  records.[N].format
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
  records.[N].rw_type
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
  records.[N].owner_type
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
  records.[N].data_layering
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
  records.[N].data_classification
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
  records.[N].schema.columns.[N].column_name
    string    Table column name.
  records.[N].schema.columns.[N].column_type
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
  records.[N].schema.columns.[N].column_type_setting
    string    Table column type settings.
  records.[N].schema.columns.[N].column_data_type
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
  records.[N].schema.columns.[N].column_data_type_setting
    string    Table column data type setting
  records.[N].schema.columns.[N].nullable
    boolean    Empty or not.
  records.[N].schema.columns.[N].array
    boolean    Array or not.
  records.[N].schema.columns.[N].depth
    integer    Depth.
  records.[N].schema.columns.[N].parent_name
    string    Parent-level name.
  records.[N].schema.columns.[N].own_name
    string    Name.
  records.[N].schema.columns.[N].column_display_setting.mapping_required
    boolean    Whether the mapping is mandatory.
  records.[N].schema.columns.[N].column_display_setting.group_sequence_number
    integer    Group sequence number.
  records.[N].schema.columns.[N].column_display_setting.intra_group_sequence_number
    integer    Group sequence number.
  records.[N].schema.columns.[N].column_display_setting.value_type
    string    Value type.
  records.[N].schema.columns.[N].column_display_setting.value_qualified
    string    Valid value.
  records.[N].schema.columns.[N].column_display_setting.display_name
    string    Display name.
  records.[N].schema.columns.[N].column_display_setting.display_description
    string    Display description.
  records.[N].schema.columns.[N].column_display_setting.group_name
    string    Group name.
  records.[N].schema.columns.[N].column_sequence_number
    integer    Column No.
  records.[N].schema.primary_key.[N]
    array<string>    Table primary key element name.
  records.[N].schema.partition.[N]
    array<string>    Table partition element.
  records.[N].schema.watermark_column
    string    Table watermark column element.
  records.[N].schema.watermark_interval
    number    Table watermark delay interval.
  records.[N].schema.time_filter
    string    Table time filter column.
  records.[N].storage_setting.application_index
    string    Application index.
  records.[N].storage_setting.application_topic
    string    Application theme.
  records.[N].storage_setting.application_data_class_id
    string    Application data class ID.
  records.[N].storage_setting.streaming_bandwidth
    number    Streaming bandwidth (MB/s).
  records.[N].storage_setting.streaming_partition
    integer    Streaming partition.
  records.[N].storage_setting.streaming_retention_size
    integer    Streaming capacity.
  records.[N].storage_setting.streaming_dataspace_id
    string    Streaming data space ID.
  records.[N].storage_setting.index_storage_period
    integer    Index storage period.
  records.[N].storage_setting.index_storage_size
    integer    Index storage size.
  records.[N].storage_setting.index_shards
    integer    Number of index shards.
  records.[N].storage_setting.index_replicas
    integer    Number of index replicas.
  records.[N].storage_setting.lake_storage_period
    integer    Data lake storage period.
  records.[N].storage_setting.lake_partition_setting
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
  records.[N].storage_setting.lake_expiration_status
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
  records.[N].display_setting.columns.[N].column_name
    string    Table column name.
  records.[N].display_setting.columns.[N].column_alias
    string    Table column alias.
  records.[N].display_setting.columns.[N].display_by_default
    boolean    Whether to use default display settings.
  records.[N].display_setting.format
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
  records.[N].create_time
    integer    Timestamp, in ms.
  records.[N].update_time
    integer    Timestamp, in ms.
  records.[N].delete_time
    integer    Timestamp, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "category": "INDEX",
      "create_time": 1709610477056,
      "data_classification": "FACTUAL_DATA",
      "delete_time": 0,
      "description": "test",
      "directory": "test",
      "format": "JSON",
      "lock_status": "UNLOCKED",
      "owner_type": "SYSTEM",
      "pipe_id": "8660f159-932b-4b76-831c-4882850e4c18",
      "process_error": "NONE",
      "process_status": "COMPLETED",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "rw_type": "READ_WRITE",
      "schema": {
        "columns": [
          {
            "array": false,
            "column_data_type": "TIMESTAMP_LTZ",
            "column_data_type_setting": "3",
            "column_name": "__time",
            "column_sequence_number": 0,
            "column_type": "PHYSICAL",
            "depth": 0,
            "nullable": true,
            "own_name": "__time",
            "parent_name": ""
          },
          {
            "array": false,
            "column_data_type": "ROW",
            "column_name": "dest_asset",
            "column_sequence_number": 0,
            "column_type": "PHYSICAL",
            "depth": 0,
            "nullable": true,
            "own_name": "dest_asset",
            "parent_name": ""
          }
        ],
        "partition": [],
        "primary_key": [],
        "time_filter": "__time",
        "watermark_column": "__time",
        "watermark_interval": 0
      },
      "storage_setting": {
        "index_replicas": 1,
        "index_shards": 1,
        "index_storage_period": 7,
        "index_storage_size": 500
      },
      "table_alias": "test_alias",
      "table_id": "96c0b2f1-57db-4ba6-8039-24ab39717aaf",
      "table_name": "i_sec_waf_access",
      "update_time": 1709610480592,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
