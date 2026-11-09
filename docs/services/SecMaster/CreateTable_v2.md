# CreateTable

创建表

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --category
    required    string    body    **参数解释**:
    目录类型
    - STREAMING 实时流
    - INDEX 索引
    - APPLICATION 应用
    - TENANT_BUCKET 租户桶
    - LAKE 数据湖
    
    **约束限制**
    不涉及
    **取值范围**:
    - STREAMING
    - INDEX
    - APPLICATION
    - TENANT_BUCKET
    - LAKE
    
    **默认值**
    不涉及
  --format
    required    string    body    **参数解释**:
    表格式
    - JSON Json格式
    - DEBEZIUM_JSON Debezium JSON 格式
    - CSV CSV格式
    - PARQUET PARQUET格式
    - ORC ORC格式
    
    **约束限制**
    不涉及
    **取值范围**:
    - JSON
    - DEBEZIUM_JSON
    - CSV
    - PARQUET
    - ORC
    
    **默认值**
    不涉及
  --table_alias
    required    string    body    表别名
  --table_name
    required    string    body    表名称
  --create_policy
    optional    string    body    **参数解释**:
    创建政策
    - SYS_INIT_INDEX_APP_TBL 系统初始化索引应用表
    - DEFAULT 默认
    
    **约束限制**
    不涉及
    **取值范围**:
    - SYS_INIT_INDEX_APP_TBL
    - DEFAULT
    
    **默认值**
    不涉及
  --data_classification
    optional    string    body    **参数解释**:
    数据分类
    - FACTUAL_DATA 事实数据
    - DIMENSION_DATA 维度数据
    
    **约束限制**
    不涉及
    **取值范围**:
    - FACTUAL_DATA
    - DIMENSION_DATA
    
    **默认值**
    不涉及
  --description
    optional    string    body    表相关描述
  --description_en
    optional    string    body    表相关描述
  --description_fr
    optional    string    body    表相关描述
  --directory
    optional    string    body    目录分组
  --directory_en
    optional    string    body    目录分组
  --directory_fr
    optional    string    body    目录分组
  --display_setting.columns.[N].column_alias
    optional    string    body    表格列别名
  --display_setting.columns.[N].column_name
    optional    string    body    表格列名称
  --display_setting.columns.[N].display_by_default
    optional    boolean    body    是否默认展示
  --display_setting.format
    optional    string    body    **参数解释**:
    表展示设置
    - TABLE 表展示
    - RAW 原始数据展示
    
    **约束限制**
    不涉及
    **取值范围**:
    - TABLE
    - RAW
    
    **默认值**
    不涉及
  --schema.columns.[N].array
    optional    boolean    body    是否为数组
  --schema.columns.[N].column_data_type
    optional    string    body    **参数解释**:
    列字段数据类型
    - ROW 行类型
    - MAP_STRING 字符串映射类型
    - MAP_DECIMAL 小数映射类型
    - TINYINT 微整型
    - SMALLINT 小整型
    - INT 整型
    - BIGINT 长整型
    - DECIMAL 精确小数类型
    - FLOAT 单精度浮点数
    - DOUBLE 双精度浮点数
    - CHAR 定长字符串
    - VARCHAR 不定长字符串
    - STRING 字符串类型
    - KEYWORD 关键字类型
    - BOOLEAN 布尔类型
    - DATE 日期类型
    - TIME 时间类型
    - TIMESTAMP 时间戳类型
    - TIMESTAMP_LTZ 本地时间戳类型
    
    **约束限制**
    不涉及 
    **取值范围**:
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
    
    **默认值**
    不涉及
  --schema.columns.[N].column_data_type_setting
    optional    string    body    表格列数据类型设置
  --schema.columns.[N].column_display_setting.display_description
    optional    string    body    显示描述
  --schema.columns.[N].column_display_setting.display_name
    optional    string    body    显示名称
  --schema.columns.[N].column_display_setting.group_name
    optional    string    body    组名
  --schema.columns.[N].column_display_setting.group_sequence_number
    optional    integer    body    组顺序编号
  --schema.columns.[N].column_display_setting.intra_group_sequence_number
    optional    integer    body    组内顺序编号
  --schema.columns.[N].column_display_setting.mapping_required
    optional    boolean    body    映射是否必填
  --schema.columns.[N].column_display_setting.value_qualified
    optional    string    body    合法值
  --schema.columns.[N].column_display_setting.value_type
    optional    string    body    值类型
  --schema.columns.[N].column_name
    optional    string    body    表格列名称
  --schema.columns.[N].column_sequence_number
    optional    integer    body    列序号
  --schema.columns.[N].column_type
    optional    string    body    **参数解释**:
    列字段类型
    - PHYSICAL 物理字段
    - METADATA 元数据字段
    - VIRTUAL_METADATA 虚拟元数据字段
    - COMPUTED 计算字段
    
    **约束限制**
    不涉及 
    **取值范围**:
    - PHYSICAL
    - METADATA
    - VIRTUAL_METADATA
    - COMPUTED
    
    **默认值**
    不涉及
  --schema.columns.[N].column_type_setting
    optional    string    body    表格列类型设置
  --schema.columns.[N].depth
    optional    integer    body    深度
  --schema.columns.[N].nullable
    optional    boolean    body    是否为空
  --schema.columns.[N].own_name
    optional    string    body    所属名称
  --schema.columns.[N].parent_name
    optional    string    body    父级名称
  --schema.partition.[N]
    optional    array<string>    body    表分区元素
  --schema.primary_key.[N]
    optional    array<string>    body    表主键元素名
  --schema.time_filter
    optional    string    body    表时间过滤列
  --schema.watermark_column
    optional    string    body    表水位列元素
  --schema.watermark_interval
    optional    number    body    表水位延迟间隔
  --storage_setting.application_data_class_id
    optional    string    body    应用数据类ID
  --storage_setting.application_index
    optional    string    body    应用索引
  --storage_setting.application_topic
    optional    string    body    应用主题
  --storage_setting.index_replicas
    optional    integer    body    索引副本数
  --storage_setting.index_shards
    optional    integer    body    索引分片数
  --storage_setting.index_storage_period
    optional    integer    body    索引存储周期
  --storage_setting.index_storage_size
    optional    integer    body    索引存储大小
  --storage_setting.lake_expiration_status
    optional    string    body    **参数解释**:
    数据湖过期状态
    - NOT_EXPIRED 未过期
    - EXPIRED_PROCESSING 过期处理中
    - EXPIRED_SUCCESS 过期处理成功
    - EXPIRED_FAILURE 过期处理失败
    
    **约束限制**
    不涉及
    **取值范围**:
    - NOT_EXPIRED
    - EXPIRED_PROCESSING
    - EXPIRED_SUCCESS
    - EXPIRED_FAILURE
    
    **默认值**
    不涉及
  --storage_setting.lake_partition_setting
    optional    string    body    **参数解释**:
    时间单位
    - MINUTE10 10分钟
    - HOUR 小时
    - DAY 天
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    
    **默认值**
    不涉及
  --storage_setting.lake_storage_period
    optional    integer    body    数据湖存储周期
  --storage_setting.streaming_bandwidth
    optional    number    body    流式带宽 MB/s
  --storage_setting.streaming_dataspace_id
    optional    string    body    流式数据空间ID
  --storage_setting.streaming_partition
    optional    integer    body    流式分区
  --storage_setting.streaming_retention_size
    optional    integer    body    流式容量大小
  --table_alias_en
    optional    string    body    表别名
  --table_alias_fr
    optional    string    body    表别名
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster CreateTable/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateTable/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "category": "INDEX",
    "create_policy": "DEFAULT",
    "data_classification": "FACTUAL_DATA",
    "description": "string",
    "description_en": "string",
    "description_fr": "string",
    "directory": "目录分组",
    "directory_en": "目录分组",
    "directory_fr": "目录分组",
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster CreateTable/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project_id
    string    项目ID
  workspace_id
    string    工作空间ID
  table_id
    string    UUID
  pipe_id
    string    UUID
  table_name
    string    表名称
  table_alias
    string    表别名
  description
    string    相关描述
  directory
    string    directory 目录分组
  category
    string    **参数解释**:
    目录类型
    - STREAMING 实时流
    - INDEX 索引
    - APPLICATION 应用
    - TENANT_BUCKET 租户桶
    - LAKE 数据湖
    
    **约束限制**
    不涉及
    **取值范围**:
    - STREAMING
    - INDEX
    - APPLICATION
    - TENANT_BUCKET
    - LAKE
    
    **默认值**
    不涉及
  lock_status
    string    **参数解释**:
    表锁状态
    - LOCKED 已锁
    - UNLOCKED 未锁
    
    **约束限制**
    不涉及
    **取值范围**:
    - LOCKED
    - UNLOCKED
    
    **默认值**
    不涉及
  process_status
    string    **参数解释**:
    处理状态
    - COMPLETED 已完成
    - CREATING 创建中
    - UPDATING 更新中
    - DELETING 删除中
    - TRUNCATING 清空中
    - UPGRADING   升级中      
    - CREATE_FAILED 创建失败
    - UPDATE_FAILED 更新失败
    - DELETE_FAILED 删除失败
    - TRUNCATE_FAILED 清空失败
    - UPGRADE_FAILED 升级失败      
    
    **约束限制**
    不涉及
    **取值范围**:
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
    
    **默认值**
    不涉及
  process_error
    string    **参数解释**:
    表处理错误
    - NONE 无
    - MISSING_ASSOCIATIONS 关联缺失
    - FAILED_INIT_STORAGE_RESOURCES_WHEN_CREATING 创建时初始化存储资源失败
    - FAILED_INIT_FLINK_RESOURCES_WHEN_CREATING 创建时初始化 Flink 资源失败
    - FAILED_DELETE_FLINK_RESOURCES_WHEN_DELETING 删除时删除 Flink 资源失败
    - FAILED_DELETE_STORAGE_RESOURCES_WHEN_DELETING 删除时删除存储资源失败
    - FAILED_DELETE_ALL_RESOURCES_WHEN_DELETING 删除时删除所有资源失败
    - FAILED_UPDATE_STORAGE_SETTING 更新存储配置失败
    - FAILED_UPDATE_FLINK_SCHEMA 更新 Flink 模式失败
    - FAILED_UPDATE_STORAGE_SCHEMA 更新存储模式失败
    - FAILED_TO_APPLY_RESOURCE 应用资源失败
    - FAILED_TO_UPGRADE_RESOURCE_MODEL 升级资源模型失败
    
    **约束限制**
    不涉及
    **取值范围**:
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
    
    **默认值**
    不涉及
  format
    string    **参数解释**:
    表格式
    - JSON Json格式
    - DEBEZIUM_JSON Debezium JSON 格式
    - CSV CSV格式
    - PARQUET PARQUET格式
    - ORC ORC格式
    
    **约束限制**
    不涉及
    **取值范围**:
    - JSON
    - DEBEZIUM_JSON
    - CSV
    - PARQUET
    - ORC
    
    **默认值**
    不涉及
  rw_type
    string    **参数解释**:
    表读写类型
    - READ_ONLY 只读
    - READ_WRITE 读写
    - WRITE_ONLY 只写
    
    **约束限制**
    不涉及
    **取值范围**:
    - READ_ONLY
    - READ_WRITE
    - WRITE_ONLY
    
    **默认值**
    不涉及
  owner_type
    string    **参数解释**:
    拥有者类型
    - SYSTEM 系统
    - USER 用户
    - SYSTEM_ALLOWED_DELETE 系统可删除
    - USER_ALLOWED_DELETE 用户可删除
    
    **约束限制**
    不涉及
    **取值范围**:
    - SYSTEM
    - USER
    - SYSTEM_ALLOWED_DELETE
    - USER_ALLOWED_DELETE
    
    **默认值**
    不涉及
  data_layering
    string    **参数解释**:
    数据分层
    - ODS 操作数据存储层
    - DWS 数据汇总层
    - ADS 应用数据服务层
    
    **约束限制**
    不涉及
    **取值范围**:
    - ODS
    - DWS
    - ADS
    
    **默认值**
    不涉及
  data_classification
    string    **参数解释**:
    数据分类
    - FACTUAL_DATA 事实数据
    - DIMENSION_DATA 维度数据
    
    **约束限制**
    不涉及
    **取值范围**:
    - FACTUAL_DATA
    - DIMENSION_DATA
    
    **默认值**
    不涉及
  schema.columns.[N].column_name
    string    表格列名称
  schema.columns.[N].column_type
    string    **参数解释**:
    列字段类型
    - PHYSICAL 物理字段
    - METADATA 元数据字段
    - VIRTUAL_METADATA 虚拟元数据字段
    - COMPUTED 计算字段
    
    **约束限制**
    不涉及 
    **取值范围**:
    - PHYSICAL
    - METADATA
    - VIRTUAL_METADATA
    - COMPUTED
    
    **默认值**
    不涉及
  schema.columns.[N].column_type_setting
    string    表格列类型设置
  schema.columns.[N].column_data_type
    string    **参数解释**:
    列字段数据类型
    - ROW 行类型
    - MAP_STRING 字符串映射类型
    - MAP_DECIMAL 小数映射类型
    - TINYINT 微整型
    - SMALLINT 小整型
    - INT 整型
    - BIGINT 长整型
    - DECIMAL 精确小数类型
    - FLOAT 单精度浮点数
    - DOUBLE 双精度浮点数
    - CHAR 定长字符串
    - VARCHAR 不定长字符串
    - STRING 字符串类型
    - KEYWORD 关键字类型
    - BOOLEAN 布尔类型
    - DATE 日期类型
    - TIME 时间类型
    - TIMESTAMP 时间戳类型
    - TIMESTAMP_LTZ 本地时间戳类型
    
    **约束限制**
    不涉及 
    **取值范围**:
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
    
    **默认值**
    不涉及
  schema.columns.[N].column_data_type_setting
    string    表格列数据类型设置
  schema.columns.[N].nullable
    boolean    是否为空
  schema.columns.[N].array
    boolean    是否为数组
  schema.columns.[N].depth
    integer    深度
  schema.columns.[N].parent_name
    string    父级名称
  schema.columns.[N].own_name
    string    所属名称
  schema.columns.[N].column_display_setting.mapping_required
    boolean    映射是否必填
  schema.columns.[N].column_display_setting.group_sequence_number
    integer    组顺序编号
  schema.columns.[N].column_display_setting.intra_group_sequence_number
    integer    组内顺序编号
  schema.columns.[N].column_display_setting.value_type
    string    值类型
  schema.columns.[N].column_display_setting.value_qualified
    string    合法值
  schema.columns.[N].column_display_setting.display_name
    string    显示名称
  schema.columns.[N].column_display_setting.display_description
    string    显示描述
  schema.columns.[N].column_display_setting.group_name
    string    组名
  schema.columns.[N].column_sequence_number
    integer    列序号
  schema.primary_key.[N]
    array<string>    表主键元素名
  schema.partition.[N]
    array<string>    表分区元素
  schema.watermark_column
    string    表水位列元素
  schema.watermark_interval
    number    表水位延迟间隔
  schema.time_filter
    string    表时间过滤列
  storage_setting.application_index
    string    应用索引
  storage_setting.application_topic
    string    应用主题
  storage_setting.application_data_class_id
    string    应用数据类ID
  storage_setting.streaming_bandwidth
    number    流式带宽 MB/s
  storage_setting.streaming_partition
    integer    流式分区
  storage_setting.streaming_retention_size
    integer    流式容量大小
  storage_setting.streaming_dataspace_id
    string    流式数据空间ID
  storage_setting.index_storage_period
    integer    索引存储周期
  storage_setting.index_storage_size
    integer    索引存储大小
  storage_setting.index_shards
    integer    索引分片数
  storage_setting.index_replicas
    integer    索引副本数
  storage_setting.lake_storage_period
    integer    数据湖存储周期
  storage_setting.lake_partition_setting
    string    **参数解释**:
    时间单位
    - MINUTE10 10分钟
    - HOUR 小时
    - DAY 天
    
    **约束限制**
    不涉及
    **取值范围**:
    - MINUTE
    - HOUR
    - DAY
    
    **默认值**
    不涉及
  storage_setting.lake_expiration_status
    string    **参数解释**:
    数据湖过期状态
    - NOT_EXPIRED 未过期
    - EXPIRED_PROCESSING 过期处理中
    - EXPIRED_SUCCESS 过期处理成功
    - EXPIRED_FAILURE 过期处理失败
    
    **约束限制**
    不涉及
    **取值范围**:
    - NOT_EXPIRED
    - EXPIRED_PROCESSING
    - EXPIRED_SUCCESS
    - EXPIRED_FAILURE
    
    **默认值**
    不涉及
  display_setting.columns.[N].column_name
    string    表格列名称
  display_setting.columns.[N].column_alias
    string    表格列别名
  display_setting.columns.[N].display_by_default
    boolean    是否默认展示
  display_setting.format
    string    **参数解释**:
    表展示设置
    - TABLE 表展示
    - RAW 原始数据展示
    
    **约束限制**
    不涉及
    **取值范围**:
    - TABLE
    - RAW
    
    **默认值**
    不涉及
  create_time
    integer    毫秒时间戳
  update_time
    integer    毫秒时间戳
  delete_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
