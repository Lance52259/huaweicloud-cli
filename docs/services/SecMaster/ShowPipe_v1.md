# ShowPipe

获取数据管道详情

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipe_id
    required    string    path    管道ID
  --workspace_id
    required    string    path    工作空间ID
```

## 请求示例

```bash
hcloud SecMaster ShowPipe/v1 --cli-profile=profileName --project_id=value --pipe_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  category
    string    资源类型，例如 STREAMING_TO_INDEX
  create_by
    string    创建者信息
  create_time
    integer    创建时间戳
  delete_time
    integer    删除时间戳
  description
    string    描述信息
  directory
    string    目录路径
  owner_type
    string    所有者类型，例如 USER
  pipe_alias
    string    管道别名
  pipe_id
    string    管道ID
  pipe_name
    string    管道名称
  process_error
    string    处理错误状态，例如 NONE
  process_status
    string    处理状态，例如 COMPLETED
  project_id
    string    项目ID
  resources.[N].category
    string    资源类型，例如 STREAMING 或 INDEX
  resources.[N].create_by
    string    创建者信息
  resources.[N].create_time
    integer    创建时间戳
  resources.[N].data_classification
    string    数据分类，例如 FACTUAL_DATA
  resources.[N].data_layering
    string    数据分层，例如 ODS
  resources.[N].delete_time
    integer    删除时间戳
  resources.[N].description
    string    描述信息
  resources.[N].directory
    string    目录路径
  resources.[N].display_setting.columns.[N].column_alias
    string    列别名
  resources.[N].display_setting.columns.[N].column_name
    string    列名称
  resources.[N].display_setting.columns.[N].display_by_default
    boolean    是否默认显示
  resources.[N].display_setting.format
    string    显示格式，例如 TABLE
  resources.[N].format
    string    数据格式，例如 JSON
  resources.[N].lock_status
    string    锁定状态，例如 UNLOCKED
  resources.[N].owner_type
    string    所有者类型，例如 USER
  resources.[N].pipe_id
    string    管道ID
  resources.[N].process_error
    string    处理错误状态，例如 NONE
  resources.[N].process_status
    string    处理状态，例如 COMPLETED
  resources.[N].project_id
    string    项目ID
  resources.[N].rw_type
    string    读写类型，例如 READ_WRITE
  resources.[N].schema.columns.[N].array
    boolean    是否为数组
  resources.[N].schema.columns.[N].column_data_type
    string    列数据类型，例如 TIMESTAMP 或 INT
  resources.[N].schema.columns.[N].column_data_type_setting
    string    数据类型设置
  resources.[N].schema.columns.[N].column_name
    string    列名称
  resources.[N].schema.columns.[N].column_sequence_number
    integer    列顺序号
  resources.[N].schema.columns.[N].column_type
    string    列类型，例如 PHYSICAL
  resources.[N].schema.columns.[N].column_type_setting
    string    列类型设置
  resources.[N].schema.columns.[N].depth
    integer    深度
  resources.[N].schema.columns.[N].nullable
    boolean    是否允许为空
  resources.[N].schema.columns.[N].own_name
    string    自有名称
  resources.[N].schema.columns.[N].parent_name
    string    父名称
  resources.[N].schema.partition.[N]
    array<string>    数量
  resources.[N].schema.primary_key.[N]
    array<string>    键
  resources.[N].schema.time_filter
    string    时间过滤列
  resources.[N].schema.watermark_column
    string    水印列
  resources.[N].schema.watermark_interval
    number    水印间隔
  resources.[N].storage_setting.data_transformation_cu
    number    数据转换 CU
  resources.[N].storage_setting.index_replicas
    integer    索引副本数
  resources.[N].storage_setting.index_shards
    integer    索引分片数
  resources.[N].storage_setting.index_storage_period
    integer    索引存储周期
  resources.[N].storage_setting.index_storage_size
    integer    索引存储大小
  resources.[N].storage_setting.lake_storage_period
    integer    湖存储周期
  resources.[N].storage_setting.streaming_bandwidth
    number    流式带宽
  resources.[N].storage_setting.streaming_dataspace_id
    string    流式数据空间ID
  resources.[N].storage_setting.streaming_partition
    integer    流式分区数
  resources.[N].storage_setting.streaming_retention_size
    integer    流式保留大小
  resources.[N].storage_setting.streaming_retention_time
    integer    流式保留时间
  resources.[N].store_size_in_bytes
    integer    存储大小（字节）
  resources.[N].table_alias
    string    表别名
  resources.[N].table_id
    string    表ID
  resources.[N].table_name
    string    表名称
  resources.[N].update_by
    string    更新者信息
  resources.[N].update_time
    integer    更新时间戳
  resources.[N].workspace_id
    string    工作空间ID
  schema.columns.[N].array
    boolean    是否为数组
  schema.columns.[N].column_data_type
    string    列数据类型，例如 TIMESTAMP 或 INT
  schema.columns.[N].column_data_type_setting
    string    数据类型设置
  schema.columns.[N].column_name
    string    列名称
  schema.columns.[N].column_sequence_number
    integer    列顺序号
  schema.columns.[N].column_type
    string    列类型，例如 PHYSICAL
  schema.columns.[N].column_type_setting
    string    列类型设置
  schema.columns.[N].depth
    integer    深度
  schema.columns.[N].nullable
    boolean    是否允许为空
  schema.columns.[N].own_name
    string    自有名称
  schema.columns.[N].parent_name
    string    父名称
  schema.partition.[N]
    array<string>    数量
  schema.primary_key.[N]
    array<string>    键
  schema.time_filter
    string    时间过滤列
  schema.watermark_column
    string    水印列
  schema.watermark_interval
    number    水印间隔
  storage_setting.data_transformation_cu
    number    数据转换 CU
  storage_setting.index_replicas
    integer    索引副本数
  storage_setting.index_shards
    integer    索引分片数
  storage_setting.index_storage_period
    integer    索引存储周期
  storage_setting.index_storage_size
    integer    索引存储大小
  storage_setting.lake_storage_period
    integer    湖存储周期
  storage_setting.streaming_bandwidth
    number    流式带宽
  storage_setting.streaming_dataspace_id
    string    流式数据空间ID
  storage_setting.streaming_partition
    integer    流式分区数
  storage_setting.streaming_retention_size
    integer    流式保留大小
  storage_setting.streaming_retention_time
    integer    流式保留时间
  update_by
    string    更新者信息
  update_time
    integer    更新时间戳
  workspace_id
    string    工作空间ID
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
