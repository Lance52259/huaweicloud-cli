# CreateTable

创建表操作。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/tables`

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
  --owner_type
    required    string    body    所有者类型，USER-用户、GROUP-组、ROLE-角色
  --storage_descriptor.columns.[N].column_name
    required    string    body    列名
  --storage_descriptor.columns.[N].column_type
    required    string    body    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  --storage_descriptor.compressed
    required    boolean    body    是否启用数据压缩
  --storage_descriptor.parameters.{*}
    required    string    body    存储描述符的参数。
    key最小长度为1，最大长度为255.
    value最大长度为4000
  --table_name
    required    string    body    表名称。只能包含中文、字母、数字和下划线，且长度为1~256个字符。
  --table_type
    required    string    body    表类型，MANAGED_TABLE-内表、EXTERNAL_TABLE-外表、VIRTUAL_VIEW-视图、MATERIALIZED_VIEW-物化视图、DICTIONARY_TABLE-字典表、LAKE_TABLE-内表
  --comments
    optional    string    body    表描述信息。由用户创建表时输入，最大长度为4000个字符。
  --create_open_table_format_input.create_iceberg_table_input.partition_spec.fields.[N].field_id
    optional    integer    body    分区字段的id。
  --create_open_table_format_input.create_iceberg_table_input.partition_spec.fields.[N].name
    optional    string    body    分区字段名称。
  --create_open_table_format_input.create_iceberg_table_input.partition_spec.fields.[N].source_id
    optional    integer    body    源字段的id。
  --create_open_table_format_input.create_iceberg_table_input.partition_spec.fields.[N].transform
    optional    string    body    转换函数。
  --create_open_table_format_input.create_iceberg_table_input.partition_spec.spec_id
    optional    integer    body    分区规范id。
  --create_open_table_format_input.create_iceberg_table_input.schema.fields.[N].doc
    optional    string    body    comment
  --create_open_table_format_input.create_iceberg_table_input.schema.fields.[N].id
    optional    integer    body    字段id。
  --create_open_table_format_input.create_iceberg_table_input.schema.fields.[N].initial_default
    optional    string    body    字段初始默认值, 用于为列创建前已存在的行返回的值，设置后不可更改。仅在Iceberg format-version 3及以上版本支持。
  --create_open_table_format_input.create_iceberg_table_input.schema.fields.[N].name
    optional    string    body    字段名称。
  --create_open_table_format_input.create_iceberg_table_input.schema.fields.[N].required
    optional    boolean    body    表示这个字段是必须的还是可选的
  --create_open_table_format_input.create_iceberg_table_input.schema.fields.[N].type
    optional    string    body    字段类型, 包含 BOOLEAN, INTEGER, LONG, FLOAT, DOUBLE, DATE, TIME, TIMESTAMP, TIMESTAMP_NANO, STRING, UUID, FIXED, BINARY, DECIMAL, STRUCT, LIST, MAP
  --create_open_table_format_input.create_iceberg_table_input.schema.fields.[N].type_json
    optional    string    body    如果type字段输入了STRUCT, LIST, MAP以外的类型，此处应该为空。如果type类型输入了STRUCT, LIST, MAP，此处应该为嵌套类型json体的字符串。
  --create_open_table_format_input.create_iceberg_table_input.schema.fields.[N].write_default
    optional    string    body    字段写入默认值, 在每次写入操作时生效，覆盖显式写入的null值。
  --create_open_table_format_input.create_iceberg_table_input.schema.identifier_field_ids.[N]
    optional    array<integer>    body    字段identifier的列表，可以识别表中的记录，用作行级操作以及去重。
  --create_open_table_format_input.create_iceberg_table_input.schema.last_column_id
    optional    integer    body    为该表分配的最高列ID。
  --create_open_table_format_input.create_iceberg_table_input.schema.primary_keys.[N]
    optional    array<integer>    body    用来指定哪些field是主键，列表内填写field_id。
  --create_open_table_format_input.create_iceberg_table_input.schema.schema_id
    optional    integer    body    用来记录Iceberg表模式演化历史中模式版本的id。
  --create_open_table_format_input.create_iceberg_table_input.schema.type
    optional    string    body    固定为struct。
  --create_open_table_format_input.create_iceberg_table_input.write_order.fields.[N].direction
    optional    string    body    排序方向。
  --create_open_table_format_input.create_iceberg_table_input.write_order.fields.[N].null_order
    optional    string    body    null值的排序。
  --create_open_table_format_input.create_iceberg_table_input.write_order.fields.[N].source_id
    optional    integer    body    源字段的id。
  --create_open_table_format_input.create_iceberg_table_input.write_order.fields.[N].transform
    optional    string    body    转换函数。
  --create_open_table_format_input.create_iceberg_table_input.write_order.order_id
    optional    integer    body    排序规范的id
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].metadata.{*}
    optional    string    body    字段的元数据信息。
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].name
    optional    string    body    字段名称。
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].nullable
    optional    boolean    body    字段是否允许为null。
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].type.bit_width
    optional    integer    body    类型的位宽，适用于Int、Float等数值类型。如Int32的bit_width为32。
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].type.is_signed
    optional    boolean    body    是否为有符号类型，适用于整数类型。
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].type.list_size
    optional    integer    body    FixedSizeList类型的列表大小，表示固定大小列表中的元素数量。
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].type.name
    optional    string    body    Arrow类型名称，如Int, Float, Utf8, Bool, Date, Timestamp, List, Struct等。
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].type.precision
    optional    integer    body    Decimal类型的精度。
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].type.scale
    optional    integer    body    Decimal类型的标度。
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].type.timezone
    optional    string    body    时区信息，适用于Timestamp类型。
  --create_open_table_format_input.create_lance_table_input.schema.fields.[N].type.unit
    optional    string    body    时间单位，适用于Date、Timestamp、Time类型。如SECOND、MILLISECOND、MICROSECOND、NANOSECOND。
  --create_open_table_format_input.create_lance_table_input.schema.metadata.{*}
    optional    string    body    Schema的元数据信息，key-value形式的附加信息。
  --create_open_table_format_input.create_paimon_table_input.schema.fields.[N].description
    optional    string    body    字段描述
  --create_open_table_format_input.create_paimon_table_input.schema.fields.[N].name
    optional    string    body    字段名称
  --create_open_table_format_input.create_paimon_table_input.schema.fields.[N].nullable
    optional    boolean    body    字段是否允许为null
  --create_open_table_format_input.create_paimon_table_input.schema.fields.[N].type.length
    optional    integer    body    CHAR(n)、VARCHAR(n)、BINARY(n)、VARBINARY(n)的长度（n）
  --create_open_table_format_input.create_paimon_table_input.schema.fields.[N].type.name
    optional    string    body    Paimon类型名称
  --create_open_table_format_input.create_paimon_table_input.schema.fields.[N].type.precision
    optional    integer    body    精度，适用于 DECIMAL(p,s) 的 p（1-38），以及 TIME(p)/TIMESTAMP(p)/TIMESTAMP_LTZ(p) 的小数秒精度 p（0-9）。
  --create_open_table_format_input.create_paimon_table_input.schema.fields.[N].type.scale
    optional    integer    body    标度，适用于 DECIMAL(p,s) 的 s（0-precision）。
  --create_open_table_format_input.create_paimon_table_input.schema.options.{*}
    optional    string    body    Paimon表属性
  --create_open_table_format_input.create_paimon_table_input.schema.partition_keys.[N]
    optional    array<string>    body    分区建集合
  --create_open_table_format_input.create_paimon_table_input.schema.primary_keys.[N]
    optional    array<string>    body    主键集合
  --create_time
    optional    string    body    表创建时间
  --data_statistic_enable
    optional    boolean    body    数据概况统计开关。默认状态为开，修改table开关状态后，还需检查所属database的开关状态。例如：table与所属database开关同时打开，则数据概况统计开启。否则关闭
  --external_table_id
    optional    string    body    用户端表id，创建时指定，不可修改。
  --ignore_obs_checked
    optional    boolean    body    是否忽略内表建表时对Obs路径的限制
  --last_access_time
    optional    string    body    最近一次访问时间
  --last_analyzed_time
    optional    string    body    最近一次分析统计时间
  --owner
    optional    string    body    表所有者。只能包含字母、数字和下划线，且长度为0~49个字符。可以为null。
  --owner_auth_source_type
    optional    string    body    所有者来源：IAM-云用户、SAML-联邦、LDAP-ld用户、LOCAL-本地用户、AGENTTENANT-委托、OTHER-其它。LakeFormation服务分为一期和二期，一期响应Body无该参数。
  --parameters.{*}
    optional    string    body    表参数信息，每个键是一个键字符串，不少于 1 个字节或超过 255 个字节
    每个值是一个 UTF-8 字符串，不超过 4000 个字节
  --partition_keys.[N].advance_column_type
    optional    string    body    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  --partition_keys.[N].column_name
    optional    string    body    列名
  --partition_keys.[N].column_type
    optional    string    body    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  --partition_keys.[N].comment
    optional    string    body    列描述信息
  --retention
    optional    integer    body    表保留时间
  --storage_descriptor.bucket_columns.[N]
    optional    array<string>    body    分桶字段
  --storage_descriptor.columns.[N].advance_column_type
    optional    string    body    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  --storage_descriptor.columns.[N].comment
    optional    string    body    列描述信息
  --storage_descriptor.input_format
    optional    string    body    输入格式
  --storage_descriptor.location
    optional    string    body    存储路径
  --storage_descriptor.number_of_buckets
    optional    integer    body    分桶的桶数量
  --storage_descriptor.output_format
    optional    string    body    输出格式
  --storage_descriptor.serde_info.name
    optional    string    body    名字信息
  --storage_descriptor.serde_info.parameters.{*}
    optional    string    body    参数数组。
    key最小值1，最大值255
    value最大值4000
  --storage_descriptor.serde_info.serialization_library
    optional    string    body    实现序列化/反序列化的类
  --storage_descriptor.skewed_info.skewed_column_names.[N]
    optional    array<string>    body    数据偏移列的列表
  --storage_descriptor.skewed_info.skewed_column_value_location_maps.{*}
    optional    string    body    偏斜值和地址的映射关系.
  --storage_descriptor.skewed_info.skewed_column_values.[N].[N]
    optional    array<string>    body    -
  --storage_descriptor.sort_columns.[N].column
    optional    string    body    列的名称
  --storage_descriptor.sort_columns.[N].sort_order
    optional    integer    body    指示是按升序 (== 1) 还是降序 (==0) 对列进行排序
  --storage_descriptor.stored_as_sub_directories
    optional    boolean    body    数据是否会存放在子目录中
  --table_format
    optional    string    body    表格式，支持HIVE、ICEBERG、LANCE、PAIMON
  --view_expanded_text
    optional    string    body    如果表是视图，则为视图的扩展文本；否则为 null
  --view_original_text
    optional    string    body    如果表是视图，则为视图的原始文本；否则为 null
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation CreateTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation CreateTable --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "comments": "string",
    "create_open_table_format_input": {
      "create_iceberg_table_input": {
        "partition_spec": {
          "fields": [
            {
              "field_id": 0,
              "name": "string",
              "source_id": 0,
              "transform": "string"
            }
          ],
          "spec_id": 0
        },
        "schema": {
          "fields": [
            {
              "doc": "string",
              "id": 0,
              "initial_default": "string",
              "name": "string",
              "required": true,
              "type": "string",
              "type_json": "string",
              "write_default": "string"
            }
          ],
          "identifier_field_ids": [
            {}
          ],
          "last_column_id": 0,
          "primary_keys": [
            {}
          ],
          "schema_id": 0,
          "type": "string"
        },
        "write_order": {
          "fields": [
            {
              "direction": "ASC",
              "null_order": "NULLS_FIRST",
              "source_id": 0,
              "transform": "string"
            }
          ],
          "order_id": 0
        }
      },
      "create_lance_table_input": {
        "schema": {
          "fields": [
            {
              "metadata": {
                "{*}": "value"
              },
              "name": "string",
              "nullable": true,
              "type": {
                "bit_width": 0,
                "is_signed": true,
                "list_size": 0,
                "name": "string",
                "precision": 0,
                "scale": 0,
                "timezone": "string",
                "unit": "string"
              }
            }
          ],
          "metadata": {
            "{*}": "value"
          }
        }
      },
      "create_paimon_table_input": {
        "schema": {
          "fields": [
            {
              "description": "string",
              "name": "string",
              "nullable": true,
              "type": {
                "length": 0,
                "name": "string",
                "precision": 0,
                "scale": 0
              }
            }
          ],
          "options": {
            "{*}": "value"
          },
          "partition_keys": [
            {}
          ],
          "primary_keys": [
            {}
          ]
        }
      }
    },
    "create_time": "string",
    "data_statistic_enable": true,
    "external_table_id": "string",
    "ignore_obs_checked": true,
    "last_access_time": "string",
    "last_analyzed_time": "string",
    "owner": "zhangsan",
    "owner_auth_source_type": "IAM",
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
    "view_expanded_text": "string",
    "view_original_text": "string"
  },
  "path": {
    "catalog_name": "value",
    "database_name": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation CreateTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "catalog_name": "catcd6359b2a15f42dc90fca897c15db00a",
  "comments": "comment info",
  "create_time": "2023-05-31T02:03:44.016+00:00",
  "database_name": "dbbf565489e3d04b2d8ca03d6e3d48486f",
  "last_access_time": "2023-05-31T02:03:43.000+00:00",
  "last_analyzed_time": "2023-05-31T02:03:43.000+00:00",
  "owner": "onebox",
  "owner_type": "USER",
  "parameters": {
    "classification": "other",
    "key1": "value1",
    "transient_lastDdlTime": "120"
  },
  "partition_keys": [
    {
      "column_name": "column_prefix0",
      "column_type": "string",
      "comment": "8be09e713e6b46a08b375b662f93e195"
    },
    {
      "column_name": "column_prefix1",
      "column_type": "string",
      "comment": "6874d3047a6c494696438fc64d9a0194"
    }
  ],
  "retention": 1000,
  "storage_descriptor": {
    "bucket_columns": [],
    "columns": [
      {
        "column_name": "column_prefix0",
        "column_type": "string",
        "comment": "5a2968f6141c4d40969c935c39b5accc"
      },
      {
        "column_name": "column_prefix1",
        "column_type": "string",
        "comment": "39ac0d5c26ce47d8948a5ea49a455742"
      },
      {
        "column_name": "column_prefix2",
        "column_type": "string",
        "comment": "a8d51537564a4042ab3d88a0acfccf83"
      },
      {
        "column_name": "column_prefix3",
        "column_type": "string",
        "comment": "d541dd8c95bf4d49853ae5563869821e"
      },
      {
        "column_name": "column_prefix4",
        "column_type": "string",
        "comment": "9955f7831b3b4bdc8a18c2e20b592976"
      },
      {
        "column_name": "column_prefix5",
        "column_type": "string",
        "comment": "32115b31e61245fd94162f566c6db966"
      },
      {
        "column_name": "column_prefix6",
        "column_type": "string",
        "comment": "a6d61e1ad9e14a6da94e242607369284"
      },
      {
        "column_name": "column_prefix7",
        "column_type": "string",
        "comment": "9dd785a2f6744fa2a8c5a64d78147961"
      },
      {
        "column_name": "column_prefix8",
        "column_type": "string",
        "comment": "60128f0062a949559f0c95f2656812ae"
      },
      {
        "column_name": "column_prefix9",
        "column_type": "string",
        "comment": "99d4d3e57af64bd1bb287b5a305b7225"
      }
    ],
    "compressed": false,
    "input_format": "c28e802613a342568a667aeba4961979",
    "location": "obs://location/test/database/0b288717b41a411dacdd0c9fa2e1c275",
    "number_of_buckets": 0,
    "output_format": "9bf425a38fd540c69b68366071b8bbd5",
    "parameters": {
      "64f073b0a9bd49cb8437681f3faa1538": "f4154f400e6e465cbc8b8b2033a24faf",
      "f31bf1375d4d4097b68e9816388e50a8": "881546d1b0184048b03ad20d1218104d"
    },
    "serde_info": {
      "name": "e044a1458d8c4b7a871e54243d2adb93",
      "parameters": {
        "2980009b8dfd4b3bb78a96485a3728c2": "f83395c8db5e4ac1803892b08c209799"
      },
      "serialization_library": "bb299f2201fe4da0886ecd380a1508a3"
    },
    "skewed_info": {
      "skewed_column_names": [],
      "skewed_column_value_location_maps": {},
      "skewed_column_values": []
    },
    "sort_columns": [],
    "stored_as_sub_directories": false
  },
  "table_format": "HIVE",
  "table_name": "tbl1298911dffa94c449a900ec5dfc50cf8",
  "table_type": "EXTERNAL_TABLE",
  "update_time": "2023-05-31T02:03:44.016+00:00"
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
