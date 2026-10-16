# ListTables

获取表列表

- 云服务：SecMaster（SecMaster）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/workspaces/{{workspace_id}}/siem/tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --category
    optional    string    query    **参数解释**:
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
  --exists
    optional    boolean    query    是否存在
  --limit
    optional    integer    query    **参数解释：**
    查询数据限制
    **取值范围：**
    0-1000
    **默认取值：**
    不涉及
  --offset
    optional    integer    query    **参数解释：**
    偏移量
    **取值范围：**
    0-1000000
    **默认取值：**
    0
  --sort_dir
    optional    string    query    排序顺序，支持 `ASC` 或 `DESC`。
  --sort_key
    optional    string    query    按照属性排序。
  --table_alias
    optional    string    query    表别名
  --table_id
    optional    string    query    表id
  --table_name
    optional    string    query    表名称
```

## 请求示例

1. 执行 `hcloud SecMaster ListTables/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListTables/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud SecMaster ListTables/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    表数量
  records.[N].project_id
    string    项目ID
  records.[N].workspace_id
    string    工作空间ID
  records.[N].table_id
    string    UUID
  records.[N].pipe_id
    string    UUID
  records.[N].table_name
    string    表名称
  records.[N].table_alias
    string    表别名
  records.[N].description
    string    相关描述
  records.[N].directory
    string    directory 目录分组
  records.[N].category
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
  records.[N].lock_status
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
  records.[N].process_status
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
  records.[N].process_error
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
  records.[N].format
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
  records.[N].rw_type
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
  records.[N].owner_type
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
  records.[N].data_layering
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
  records.[N].data_classification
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
  records.[N].schema.columns.[N].column_name
    string    表格列名称
  records.[N].schema.columns.[N].column_type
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
  records.[N].schema.columns.[N].column_type_setting
    string    表格列类型设置
  records.[N].schema.columns.[N].column_data_type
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
  records.[N].schema.columns.[N].column_data_type_setting
    string    表格列数据类型设置
  records.[N].schema.columns.[N].nullable
    boolean    是否为空
  records.[N].schema.columns.[N].array
    boolean    是否为数组
  records.[N].schema.columns.[N].depth
    integer    深度
  records.[N].schema.columns.[N].parent_name
    string    父级名称
  records.[N].schema.columns.[N].own_name
    string    所属名称
  records.[N].schema.columns.[N].column_display_setting.mapping_required
    boolean    映射是否必填
  records.[N].schema.columns.[N].column_display_setting.group_sequence_number
    integer    组顺序编号
  records.[N].schema.columns.[N].column_display_setting.intra_group_sequence_number
    integer    组内顺序编号
  records.[N].schema.columns.[N].column_display_setting.value_type
    string    值类型
  records.[N].schema.columns.[N].column_display_setting.value_qualified
    string    合法值
  records.[N].schema.columns.[N].column_display_setting.display_name
    string    显示名称
  records.[N].schema.columns.[N].column_display_setting.display_description
    string    显示描述
  records.[N].schema.columns.[N].column_display_setting.group_name
    string    组名
  records.[N].schema.columns.[N].column_sequence_number
    integer    列序号
  records.[N].schema.primary_key.[N]
    array<string>    表主键元素名
  records.[N].schema.partition.[N]
    array<string>    表分区元素
  records.[N].schema.watermark_column
    string    表水位列元素
  records.[N].schema.watermark_interval
    number    表水位延迟间隔
  records.[N].schema.time_filter
    string    表时间过滤列
  records.[N].storage_setting.application_index
    string    应用索引
  records.[N].storage_setting.application_topic
    string    应用主题
  records.[N].storage_setting.application_data_class_id
    string    应用数据类ID
  records.[N].storage_setting.streaming_bandwidth
    number    流式带宽 MB/s
  records.[N].storage_setting.streaming_partition
    integer    流式分区
  records.[N].storage_setting.streaming_retention_size
    integer    流式容量大小
  records.[N].storage_setting.streaming_dataspace_id
    string    流式数据空间ID
  records.[N].storage_setting.index_storage_period
    integer    索引存储周期
  records.[N].storage_setting.index_storage_size
    integer    索引存储大小
  records.[N].storage_setting.index_shards
    integer    索引分片数
  records.[N].storage_setting.index_replicas
    integer    索引副本数
  records.[N].storage_setting.lake_storage_period
    integer    数据湖存储周期
  records.[N].storage_setting.lake_partition_setting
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
  records.[N].storage_setting.lake_expiration_status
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
  records.[N].display_setting.columns.[N].column_name
    string    表格列名称
  records.[N].display_setting.columns.[N].column_alias
    string    表格列别名
  records.[N].display_setting.columns.[N].display_by_default
    boolean    是否默认展示
  records.[N].display_setting.format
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
  records.[N].create_time
    integer    毫秒时间戳
  records.[N].update_time
    integer    毫秒时间戳
  records.[N].delete_time
    integer    毫秒时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
