# UpdateTable

修改表信息。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/tables/{{table_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    catalog名称。只能包含字母、数字和下划线，且长度为1~256个字符。
  --database_name
    required    string    path    数据库名称。只能包含中文、字母、数字、下划线、中划线，且长度为1~128个字符。
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
  --table_name
    required    string    path    表名称。只能包含中文、字母、数字、下划线、中划线，且长度为1~256个字符。
  --alter_params.{*}
    optional    string    body    修改表参数映射信息，支持的参数如下：
    CASCADE: 级联删除列，如果为true则会把partition中的列也删除；如果为false则不会
    DO_NOT_UPDATE_STATS: 不更新文件级别统计信息。true则不更新；false则更新。
    STATS_GENERATED：记录本次更新的发起者。可填：TASK/UNSET。具体作用未明确。
  --is_async
    optional    boolean    body    是否异步修改，默认为false。
  --table.comments
    optional    string    body    表描述信息。由用户创建表时输入，最大长度为4000个字符。
  --table.create_time
    optional    string    body    表创建时间。
  --table.data_statistic_enable
    optional    boolean    body    数据概况统计开关。默认状态为开，修改table开关状态后，还需检查所属database的开关状态。例如：table与所属database开关同时打开，则数据概况统计开启。否则关闭
  --table.external_table_id
    optional    string    body    用户端表id，创建时指定，不可修改。
  --table.ignore_obs_checked
    optional    boolean    body    是否忽略内表建表时对Obs路径的限制。
  --table.last_access_time
    optional    string    body    最近一次访问时间。
  --table.last_analyzed_time
    optional    string    body    最近一次分析统计时间。
  --table.owner
    optional    string    body    表所有者。只能包含字母、数字和下划线，且长度为1~49个字符。
  --table.owner_type
    optional    string    body    所有者类型：USER-用户、GROUP-组、ROLE-角色。
  --table.parameters.{*}
    optional    string    body    表参数信息，每个键是一个键字符串，不少于 1 个字节或超过 255 个字节
    每个值是一个 UTF-8 字符串，不超过 10000 个字节
  --table.partition_keys.[N].advance_column_type
    optional    string    body    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  --table.partition_keys.[N].column_name
    optional    string    body    列名
  --table.partition_keys.[N].column_type
    optional    string    body    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  --table.partition_keys.[N].comment
    optional    string    body    列描述信息
  --table.retention
    optional    integer    body    表保留时间。
  --table.storage_descriptor.bucket_columns.[N]
    optional    array<string>    body    分桶字段
  --table.storage_descriptor.columns.[N].advance_column_type
    optional    string    body    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  --table.storage_descriptor.columns.[N].column_name
    optional    string    body    列名
  --table.storage_descriptor.columns.[N].column_type
    optional    string    body    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  --table.storage_descriptor.columns.[N].comment
    optional    string    body    列描述信息
  --table.storage_descriptor.compressed
    optional    boolean    body    是否启用数据压缩
  --table.storage_descriptor.input_format
    optional    string    body    输入格式
  --table.storage_descriptor.location
    optional    string    body    存储路径
  --table.storage_descriptor.number_of_buckets
    optional    integer    body    分桶的桶数量
  --table.storage_descriptor.output_format
    optional    string    body    输出格式
  --table.storage_descriptor.parameters.{*}
    optional    string    body    存储描述符的参数。
    key最小长度为1，最大长度为255.
    value最大长度为4000
  --table.storage_descriptor.serde_info.name
    optional    string    body    名字信息
  --table.storage_descriptor.serde_info.parameters.{*}
    optional    string    body    参数数组。
    key最小值1，最大值255
    value最大值4000
  --table.storage_descriptor.serde_info.serialization_library
    optional    string    body    实现序列化/反序列化的类
  --table.storage_descriptor.skewed_info.skewed_column_names.[N]
    optional    array<string>    body    数据偏移列的列表
  --table.storage_descriptor.skewed_info.skewed_column_value_location_maps.{*}
    optional    string    body    偏斜值和地址的映射关系.
  --table.storage_descriptor.skewed_info.skewed_column_values.[N].[N]
    optional    array<string>    body    -
  --table.storage_descriptor.sort_columns.[N].column
    optional    string    body    列的名称
  --table.storage_descriptor.sort_columns.[N].sort_order
    optional    integer    body    指示是按升序 (== 1) 还是降序 (==0) 对列进行排序
  --table.storage_descriptor.stored_as_sub_directories
    optional    boolean    body    数据是否会存放在子目录中
  --table.table_format
    optional    string    body    表格式。支持{HIVE,ICEBERG,LANCE,PAIMON}，默认值为HIVE。
  --table.table_name
    optional    string    body    表名称。只能包含中文、字母、数字、下划线、中划线，且长度为1~256个字符。
  --table.table_type
    optional    string    body    表类型：MANAGED_TABLE-内表、EXTERNAL_TABLE-外表、VIRTUAL_VIEW-视图、MATERIALIZED_VIEW-物化视图、DICTIONARY_TABLE字典表，LAKE_TABLE内表。
  --table.version_id
    optional    string    body    版本ID，可在修改时传入，默认为最新版本
  --table.view_expanded_text
    optional    string    body    如果表是视图，则为视图的扩展文本。
  --table.view_original_text
    optional    string    body    如果表是视图，则为视图的原始文本。
  --version_id
    optional    string    body    版本ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation UpdateTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation UpdateTable --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alter_params": {
      "{*}": "value"
    },
    "is_async": true,
    "table": {
      "comments": "string",
      "create_time": "string",
      "data_statistic_enable": true,
      "external_table_id": "string",
      "ignore_obs_checked": true,
      "last_access_time": "string",
      "last_analyzed_time": "string",
      "owner": "zhangsan",
      "owner_type": "USER",
      "parameters": {
        "{*}": "value"
      },
      "partition_keys": [
        {
          "advance_column_type": "JSON",
          "column_name": "c1",
          "column_type": "string",
          "comment": "string"
        }
      ],
      "retention": 0,
      "storage_descriptor": {
        "bucket_columns": [
          {}
        ],
        "columns": [
          {
            "advance_column_type": "JSON",
            "column_name": "c1",
            "column_type": "string",
            "comment": "string"
          }
        ],
        "compressed": true,
        "input_format": "string",
        "location": "string",
        "number_of_buckets": 0,
        "output_format": "string",
        "parameters": {
          "{*}": "value"
        },
        "serde_info": {
          "name": "string",
          "parameters": {
            "{*}": "value"
          },
          "serialization_library": "string"
        },
        "skewed_info": {
          "skewed_column_names": [
            {}
          ],
          "skewed_column_value_location_maps": {
            "{*}": "value"
          },
          "skewed_column_values": [
            {}
          ]
        },
        "sort_columns": [
          {
            "column": "string",
            "sort_order": 0
          }
        ],
        "stored_as_sub_directories": true
      },
      "table_format": "HIVE",
      "table_name": "t1",
      "table_type": "MANAGED_TABLE",
      "version_id": "6628b08a9f1c8f29a9fcc7b4",
      "view_expanded_text": "string",
      "view_original_text": "string"
    },
    "version_id": "string"
  },
  "path": {
    "catalog_name": "value",
    "database_name": "value",
    "instance_id": "value",
    "project_id": "value",
    "table_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation UpdateTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  catalog_name
    string    catalog名字
  database_name
    string    数据库名字
  table_name
    string    表名字
  create_time
    string    表创建时间
  last_access_time
    string    最后访问时间
  update_time
    string    表元数据最后一次修改时间
  last_analyzed_time
    string    上一次做列级别的统计信息计算的时间
  owner
    string    用户信息
  owner_type
    string    用户类型
  parameters.{*}
    string    参数
  partition_keys.[N].column_type
    string    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  partition_keys.[N].column_name
    string    列名
  partition_keys.[N].comment
    string    列描述信息
  partition_keys.[N].advance_column_type
    string    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  retention
    integer    表保留时间
  storage_descriptor.columns.[N].column_type
    string    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  storage_descriptor.columns.[N].column_name
    string    列名
  storage_descriptor.columns.[N].comment
    string    列描述信息
  storage_descriptor.columns.[N].advance_column_type
    string    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  storage_descriptor.location
    string    存储路径
  storage_descriptor.compressed
    boolean    是否启用数据压缩
  storage_descriptor.input_format
    string    输入格式
  storage_descriptor.output_format
    string    输出格式
  storage_descriptor.number_of_buckets
    integer    分桶的桶数量
  storage_descriptor.bucket_columns.[N]
    array<string>    分桶字段
  storage_descriptor.sort_columns.[N].column
    string    列的名称
  storage_descriptor.sort_columns.[N].sort_order
    integer    指示是按升序 (== 1) 还是降序 (==0) 对列进行排序
  storage_descriptor.serde_info.name
    string    名字信息
  storage_descriptor.serde_info.serialization_library
    string    实现序列化/反序列化的类
  storage_descriptor.serde_info.parameters.{*}
    string    参数数组。
    key最小值1，最大值255
    value最大值4000
  storage_descriptor.parameters.{*}
    string    存储描述符的参数。
    key最小长度为1，最大长度为255.
    value最大长度为4000
  storage_descriptor.skewed_info.skewed_column_names.[N]
    array<string>    数据偏移列的列表
  storage_descriptor.skewed_info.skewed_column_value_location_maps.{*}
    string    偏斜值和地址的映射关系.
  storage_descriptor.skewed_info.skewed_column_values.[N].[N]
    array<string>    -
  storage_descriptor.stored_as_sub_directories
    boolean    数据是否会存放在子目录中
  table_format
    string    表格式,支持HIVE,ICEBERG,LANCE,PAIMON
  table_type
    string    表类型
  comments
    string    表描述信息
  view_expanded_text
    string    如果表是视图，则为视图的扩展文本；否则为 null
  view_original_text
    string    如果表是视图，则为视图的原始文本；否则为 null
  catalog_id
    string    catalogID
  database_id
    string    数据库ID
  table_id
    string    表ID
  table_status
    integer    表状态，0表示正常，1表示删除中，2表示已删除，3表示恢复中，4表示清除中，5~13表示元数据更新、创建、失败、异常等中间状态
  external_table_id
    string    用户端表id，创建时指定，不可修改
  data_statistic_enable
    boolean    数据概况统计开关。默认状态为开，修改table开关状态后，还需检查所属database的开关状态
  version_id
    string    版本ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog_name": "hive",
  "comments": "",
  "create_time": "2022-11-19T03:10:14.000+00:00",
  "database_name": "dba",
  "last_access_time": "2022-12-31T23:59:59.000+00:00",
  "last_analyzed_time": null,
  "owner": "lakeformation",
  "owner_type": "USER",
  "parameters": {
    "classification": "avro",
    "transient_lastDdlTime": "1668827414",
    "ww": "ww",
    "www": "ww",
    "wwww": "ww"
  },
  "partition_keys": [],
  "retention": 0,
  "storage_descriptor": {
    "bucket_columns": [],
    "columns": [
      {
        "column_name": "ww",
        "column_type": "tinyint",
        "comment": null
      }
    ],
    "compressed": true,
    "input_format": "org.apache.hadoop.hive.ql.io.avro.AvroContainerInputFormat",
    "location": "obs://lakeformation/test",
    "number_of_buckets": 0,
    "output_format": "org.apache.hadoop.hive.ql.io.avro.AvroContainerOutputFormat",
    "parameters": {},
    "serde_info": {
      "name": "name",
      "parameters": {
        "serialization.format": "1"
      },
      "serialization_library": "org.apache.hadoop.hive.serde2.avro.AvroSerDe"
    },
    "skewed_info": {
      "skewed_column_names": [],
      "skewed_column_value_location_maps": {},
      "skewed_column_values": []
    },
    "sort_columns": [],
    "stored_as_sub_directories": false
  },
  "table_name": "www",
  "table_type": "MANAGED_TABLE",
  "update_time": null,
  "view_expanded_text": "",
  "view_original_text": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "error_code": null,
    "error_msg": null,
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
