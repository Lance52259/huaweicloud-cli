# ShowPipe

This API is used to obtain data pipeline details.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipe_id
    required    string    path    Pipeline ID.
  --workspace_id
    required    string    path    Workspace ID.
```

## Examples

```bash
hcloud SecMaster ShowPipe/v1 --cli-profile=profileName --project_id=value --pipe_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  category
    string    Resource type, for example, STREAMING_TO_INDEX.
  create_by
    string    Creator information.
  create_time
    integer    Creation timestamp.
  delete_time
    integer    Deletion timestamp.
  description
    string    Description.
  directory
    string    Directory path.
  owner_type
    string    Owner type, for example, USER.
  pipe_alias
    string    Pipeline alias.
  pipe_id
    string    Pipeline ID.
  pipe_name
    string    Pipeline name.
  process_error
    string    Processing error status, for example, NONE.
  process_status
    string    Processing status, for example, COMPLETED.
  project_id
    string    Project ID.
  resources.[N].category
    string    Resource type, for example, STREAMING or INDEX.
  resources.[N].create_by
    string    Creator information.
  resources.[N].create_time
    integer    Creation timestamp.
  resources.[N].data_classification
    string    Data classification, for example, FACTUAL_DATA.
  resources.[N].data_layering
    string    Data layers, for example, ODS.
  resources.[N].delete_time
    integer    Deletion timestamp.
  resources.[N].description
    string    Description.
  resources.[N].directory
    string    Directory path.
  resources.[N].display_setting.columns.[N].column_alias
    string    Column alias.
  resources.[N].display_setting.columns.[N].column_name
    string    Column name.
  resources.[N].display_setting.columns.[N].display_by_default
    boolean    Whether to display by default.
  resources.[N].display_setting.format
    string    Display format, for example, TABLE.
  resources.[N].format
    string    Data format, for example, JSON.
  resources.[N].lock_status
    string    Lock status, for example, UNLOCKED.
  resources.[N].owner_type
    string    Owner type, for example, USER.
  resources.[N].pipe_id
    string    Pipeline ID.
  resources.[N].process_error
    string    Processing error status, for example, NONE.
  resources.[N].process_status
    string    Processing status, for example, COMPLETED.
  resources.[N].project_id
    string    Project ID.
  resources.[N].rw_type
    string    Read/Write type, for example, READ_WRITE.
  resources.[N].schema.columns.[N].array
    boolean    Array or not.
  resources.[N].schema.columns.[N].column_data_type
    string    Column data type, for example, TIMESTAMP or INT.
  resources.[N].schema.columns.[N].column_data_type_setting
    string    Data type settings.
  resources.[N].schema.columns.[N].column_name
    string    Column name.
  resources.[N].schema.columns.[N].column_sequence_number
    integer    Column No.
  resources.[N].schema.columns.[N].column_type
    string    Column type, for example, PHYSICAL.
  resources.[N].schema.columns.[N].column_type_setting
    string    Column type settings.
  resources.[N].schema.columns.[N].depth
    integer    Depth.
  resources.[N].schema.columns.[N].nullable
    boolean    Whether the value can be empty.
  resources.[N].schema.columns.[N].own_name
    string    In-house name.
  resources.[N].schema.columns.[N].parent_name
    string    Parent name.
  resources.[N].schema.partition.[N]
    array<string>    Quantity.
  resources.[N].schema.primary_key.[N]
    array<string>    Key.
  resources.[N].schema.time_filter
    string    Time filter column.
  resources.[N].schema.watermark_column
    string    Watermark column.
  resources.[N].schema.watermark_interval
    number    Watermark spacing.
  resources.[N].storage_setting.data_transformation_cu
    number    Data conversion CU.
  resources.[N].storage_setting.index_replicas
    integer    Number of index replicas.
  resources.[N].storage_setting.index_shards
    integer    Number of index shards.
  resources.[N].storage_setting.index_storage_period
    integer    Index storage period.
  resources.[N].storage_setting.index_storage_size
    integer    Index storage size.
  resources.[N].storage_setting.lake_storage_period
    integer    Lake storage period.
  resources.[N].storage_setting.streaming_bandwidth
    number    Streaming bandwidth.
  resources.[N].storage_setting.streaming_dataspace_id
    string    Streaming data space ID.
  resources.[N].storage_setting.streaming_partition
    integer    Number of streaming partitions.
  resources.[N].storage_setting.streaming_retention_size
    integer    Reserved stream size.
  resources.[N].storage_setting.streaming_retention_time
    integer    Reserved stream time.
  resources.[N].store_size_in_bytes
    integer    Storage size (in byte).
  resources.[N].table_alias
    string    Table alias.
  resources.[N].table_id
    string    Table ID.
  resources.[N].table_name
    string    Table name.
  resources.[N].update_by
    string    Updater information.
  resources.[N].update_time
    integer    Update timestamp.
  resources.[N].workspace_id
    string    Workspace ID.
  schema.columns.[N].array
    boolean    Array or not.
  schema.columns.[N].column_data_type
    string    Column data type, for example, TIMESTAMP or INT.
  schema.columns.[N].column_data_type_setting
    string    Data type settings.
  schema.columns.[N].column_name
    string    Column name.
  schema.columns.[N].column_sequence_number
    integer    Column No.
  schema.columns.[N].column_type
    string    Column type, for example, PHYSICAL.
  schema.columns.[N].column_type_setting
    string    Column type settings.
  schema.columns.[N].depth
    integer    Depth.
  schema.columns.[N].nullable
    boolean    Whether the value can be empty.
  schema.columns.[N].own_name
    string    In-house name.
  schema.columns.[N].parent_name
    string    Parent name.
  schema.partition.[N]
    array<string>    Quantity.
  schema.primary_key.[N]
    array<string>    Key.
  schema.time_filter
    string    Time filter column.
  schema.watermark_column
    string    Watermark column.
  schema.watermark_interval
    number    Watermark spacing.
  storage_setting.data_transformation_cu
    number    Data conversion CU.
  storage_setting.index_replicas
    integer    Number of index replicas.
  storage_setting.index_shards
    integer    Number of index shards.
  storage_setting.index_storage_period
    integer    Index storage period.
  storage_setting.index_storage_size
    integer    Index storage size.
  storage_setting.lake_storage_period
    integer    Lake storage period.
  storage_setting.streaming_bandwidth
    number    Streaming bandwidth.
  storage_setting.streaming_dataspace_id
    string    Streaming data space ID.
  storage_setting.streaming_partition
    integer    Number of streaming partitions.
  storage_setting.streaming_retention_size
    integer    Reserved stream size.
  storage_setting.streaming_retention_time
    integer    Reserved stream time.
  update_by
    string    Updater information.
  update_time
    integer    Update timestamp.
  workspace_id
    string    Workspace ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category": "STREAMING_TO_INDEX",
  "create_by": "test_user",
  "create_time": 1754998254580,
  "delete_time": 0,
  "description": "test123",
  "directory": "",
  "owner_type": "USER",
  "pipe_alias": "test",
  "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
  "pipe_name": "cp1_0812",
  "process_error": "NONE",
  "process_status": "COMPLETED",
  "project_id": "c796dfc5f1644915ae072b7642a2cd93",
  "resources": [
    {
      "category": "STREAMING",
      "create_by": "test_user",
      "create_time": 1754998254806,
      "data_classification": "FACTUAL_DATA",
      "data_layering": "ODS",
      "delete_time": 0,
      "description": "",
      "directory": "",
      "display_setting": {
        "columns": [
          {
            "column_alias": "",
            "column_name": "ctime",
            "display_by_default": false
          },
          {
            "column_alias": "",
            "column_name": "age",
            "display_by_default": false
          },
          {
            "column_alias": "",
            "column_name": "test_add",
            "display_by_default": true
          }
        ],
        "format": "TABLE"
      },
      "format": "JSON",
      "lock_status": "UNLOCKED",
      "owner_type": "USER",
      "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
      "process_error": "NONE",
      "process_status": "COMPLETED",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "rw_type": "READ_WRITE",
      "schema": {
        "columns": [
          {
            "array": false,
            "column_data_type": "TIMESTAMP",
            "column_data_type_setting": "3",
            "column_name": "ctime",
            "column_sequence_number": 0,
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
            "column_sequence_number": 0,
            "column_type": "PHYSICAL",
            "column_type_setting": "",
            "depth": 0,
            "nullable": true,
            "own_name": "age",
            "parent_name": ""
          },
          {
            "array": false,
            "column_data_type": "BIGINT",
            "column_data_type_setting": "",
            "column_name": "test_add",
            "column_sequence_number": 0,
            "column_type": "PHYSICAL",
            "column_type_setting": "",
            "depth": 0,
            "nullable": true,
            "own_name": "test_add",
            "parent_name": ""
          }
        ],
        "partition": [],
        "primary_key": [],
        "time_filter": "ctime",
        "watermark_column": "ctime",
        "watermark_interval": 5
      },
      "storage_setting": {
        "streaming_bandwidth": 0.5,
        "streaming_dataspace_id": "f5f1e499-005e-4ad6-8c64-d6bb4b3135f1",
        "streaming_partition": 1,
        "streaming_retention_size": 2048,
        "streaming_retention_time": 120
      },
      "store_size_in_bytes": 0,
      "table_alias": "Streaming_test",
      "table_id": "d22b2659-d84c-4bfd-8c1c-889b7c5f7e36",
      "table_name": "s_cp1_0812",
      "update_by": "test_user",
      "update_time": 1768383762008,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    },
    {
      "category": "INDEX",
      "create_by": "test_user",
      "create_time": 1754998267216,
      "data_classification": "FACTUAL_DATA",
      "data_layering": "ODS",
      "delete_time": 0,
      "description": "",
      "directory": "",
      "display_setting": {
        "columns": [
          {
            "column_alias": "",
            "column_name": "ctime",
            "display_by_default": false
          },
          {
            "column_alias": "",
            "column_name": "age",
            "display_by_default": false
          },
          {
            "column_alias": "",
            "column_name": "test_add",
            "display_by_default": true
          }
        ],
        "format": "TABLE"
      },
      "format": "JSON",
      "lock_status": "UNLOCKED",
      "owner_type": "USER",
      "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
      "process_error": "NONE",
      "process_status": "COMPLETED",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "rw_type": "READ_WRITE",
      "schema": {
        "columns": [
          {
            "array": false,
            "column_data_type": "TIMESTAMP",
            "column_data_type_setting": "3",
            "column_name": "ctime",
            "column_sequence_number": 0,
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
            "column_sequence_number": 0,
            "column_type": "PHYSICAL",
            "column_type_setting": "",
            "depth": 0,
            "nullable": true,
            "own_name": "age",
            "parent_name": ""
          },
          {
            "array": false,
            "column_data_type": "BIGINT",
            "column_data_type_setting": "",
            "column_name": "test_add",
            "column_sequence_number": 0,
            "column_type": "PHYSICAL",
            "column_type_setting": "",
            "depth": 0,
            "nullable": true,
            "own_name": "test_add",
            "parent_name": ""
          }
        ],
        "partition": [],
        "primary_key": [],
        "time_filter": "ctime",
        "watermark_column": "ctime",
        "watermark_interval": 5
      },
      "storage_setting": {
        "index_replicas": 1,
        "index_shards": 1,
        "index_storage_period": 3,
        "index_storage_size": 100
      },
      "store_size_in_bytes": 0,
      "table_alias": "Index_test",
      "table_id": "0114aa4c-5a1b-4333-a970-2026b15a98f3",
      "table_name": "i_cp1_0812",
      "update_by": "test_user",
      "update_time": 1768383768880,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    },
    {
      "category": "STREAMING",
      "create_by": "test_user",
      "create_time": 1754998254806,
      "data_classification": "FACTUAL_DATA",
      "data_layering": "ODS",
      "delete_time": 0,
      "description": "",
      "directory": "",
      "display_setting": {
        "columns": [
          {
            "column_alias": "",
            "column_name": "ctime",
            "display_by_default": false
          },
          {
            "column_alias": "",
            "column_name": "age",
            "display_by_default": false
          },
          {
            "column_alias": "",
            "column_name": "test_add",
            "display_by_default": true
          }
        ],
        "format": "TABLE"
      },
      "format": "JSON",
      "lock_status": "UNLOCKED",
      "owner_type": "USER",
      "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
      "process_error": "NONE",
      "process_status": "COMPLETED",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "rw_type": "READ_WRITE",
      "schema": {
        "columns": [
          {
            "array": false,
            "column_data_type": "TIMESTAMP",
            "column_data_type_setting": "3",
            "column_name": "ctime",
            "column_sequence_number": 0,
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
            "column_sequence_number": 0,
            "column_type": "PHYSICAL",
            "column_type_setting": "",
            "depth": 0,
            "nullable": true,
            "own_name": "age",
            "parent_name": ""
          },
          {
            "array": false,
            "column_data_type": "BIGINT",
            "column_data_type_setting": "",
            "column_name": "test_add",
            "column_sequence_number": 0,
            "column_type": "PHYSICAL",
            "column_type_setting": "",
            "depth": 0,
            "nullable": true,
            "own_name": "test_add",
            "parent_name": ""
          }
        ],
        "partition": [],
        "primary_key": [],
        "time_filter": "ctime",
        "watermark_column": "ctime",
        "watermark_interval": 5
      },
      "storage_setting": {
        "streaming_bandwidth": 0.5,
        "streaming_dataspace_id": "f5f1e499-005e-4ad6-8c64-d6bb4b3135f1",
        "streaming_partition": 1,
        "streaming_retention_size": 2048,
        "streaming_retention_time": 120
      },
      "store_size_in_bytes": 0,
      "table_alias": "Streaming_test",
      "table_id": "d22b2659-d84c-4bfd-8c1c-889b7c5f7e36",
      "table_name": "s_cp1_0812",
      "update_by": "test_user",
      "update_time": 1768383762008,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    },
    {
      "category": "INDEX",
      "create_by": "test_user",
      "create_time": 1754998267216,
      "data_classification": "FACTUAL_DATA",
      "data_layering": "ODS",
      "delete_time": 0,
      "description": "",
      "directory": "",
      "display_setting": {
        "columns": [
          {
            "column_alias": "",
            "column_name": "ctime",
            "display_by_default": false
          },
          {
            "column_alias": "",
            "column_name": "age",
            "display_by_default": false
          },
          {
            "column_alias": "",
            "column_name": "test_add",
            "display_by_default": true
          }
        ],
        "format": "TABLE"
      },
      "format": "JSON",
      "lock_status": "UNLOCKED",
      "owner_type": "USER",
      "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
      "process_error": "NONE",
      "process_status": "COMPLETED",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "rw_type": "READ_WRITE",
      "schema": {
        "columns": [
          {
            "array": false,
            "column_data_type": "TIMESTAMP",
            "column_data_type_setting": "3",
            "column_name": "ctime",
            "column_sequence_number": 0,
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
            "column_sequence_number": 0,
            "column_type": "PHYSICAL",
            "column_type_setting": "",
            "depth": 0,
            "nullable": true,
            "own_name": "age",
            "parent_name": ""
          },
          {
            "array": false,
            "column_data_type": "BIGINT",
            "column_data_type_setting": "",
            "column_name": "test_add",
            "column_sequence_number": 0,
            "column_type": "PHYSICAL",
            "column_type_setting": "",
            "depth": 0,
            "nullable": true,
            "own_name": "test_add",
            "parent_name": ""
          }
        ],
        "partition": [],
        "primary_key": [],
        "time_filter": "ctime",
        "watermark_column": "ctime",
        "watermark_interval": 5
      },
      "storage_setting": {
        "index_replicas": 1,
        "index_shards": 1,
        "index_storage_period": 3,
        "index_storage_size": 100
      },
      "store_size_in_bytes": 0,
      "table_alias": "Index_test",
      "table_id": "0114aa4c-5a1b-4333-a970-2026b15a98f3",
      "table_name": "i_cp1_0812",
      "update_by": "test_user",
      "update_time": 1768383768880,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    },
    {
      "create_by": "test_user",
      "create_time": 1754998279696,
      "delete_time": 0,
      "description": "test123",
      "directory": "",
      "owner_type": "SYSTEM",
      "pipe_id": "7bdb801d-a761-451e-97bb-5c1d172ee442",
      "process_error": "NONE",
      "process_status": "COMPLETED",
      "project_id": "c796dfc5f1644915ae072b7642a2cd93",
      "update_by": "test_user",
      "update_time": 1768382940577,
      "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
    }
  ],
  "schema": {
    "columns": [
      {
        "array": false,
        "column_data_type": "TIMESTAMP",
        "column_data_type_setting": "3",
        "column_name": "ctime",
        "column_sequence_number": 0,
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
        "column_sequence_number": 0,
        "column_type": "PHYSICAL",
        "column_type_setting": "",
        "depth": 0,
        "nullable": true,
        "own_name": "age",
        "parent_name": ""
      },
      {
        "array": false,
        "column_data_type": "BIGINT",
        "column_data_type_setting": "",
        "column_name": "test_add",
        "column_sequence_number": 0,
        "column_type": "PHYSICAL",
        "column_type_setting": "",
        "depth": 0,
        "nullable": true,
        "own_name": "test_add",
        "parent_name": ""
      }
    ],
    "partition": [],
    "primary_key": [],
    "time_filter": "ctime",
    "watermark_column": "ctime",
    "watermark_interval": 5
  },
  "storage_setting": {
    "data_transformation_cu": 0.25,
    "index_shards": 1,
    "index_storage_period": 3,
    "index_storage_size": 100,
    "lake_storage_period": 0,
    "streaming_bandwidth": 0.5,
    "streaming_dataspace_id": "f5f1e499-005e-4ad6-8c64-d6bb4b3135f1",
    "streaming_partition": 1
  },
  "update_by": "test_user",
  "update_time": 1768383768886,
  "workspace_id": "5317af6c-aea0-4bd2-bd6b-08de5fd3b155"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
