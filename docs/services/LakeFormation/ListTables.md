# ListTables

返回数据库下符合查询条件的表的元数据信息，不支持事务操作。
当表名通配符或表类型不为空时，优先根据表名和类型筛选过滤。
当表名通配符或表类型为空时，再根据属性筛选过滤。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/tables`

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
  --deleted
    optional    boolean    query    是否查询被删除元数据。
  --filter
    optional    string    query    过滤条件字符串，可以按照属性查询表。
    支持的属性查找包括：
    HIVE_FILTER_FIELD_OWNER
    HIVE_FILTER_FIELD_LAST_ACCESS
    HIVE_FILTER_FIELD_PARAMS
  --include_fields
    optional    string    query    包含字段，非必填，多个字段使用英文逗号分隔，不填时返回全部字段，当前暂只支持name
  --limit
    optional    integer    query    查询返回条数。默认值为100。最小值为1，最大值为1000。当include_fields只包含name时，最大值可以为5000
  --marker
    optional    string    query    查询的起始记录ID。最小长度为0，最大长度为256。
  --reverse_page
    optional    boolean    query    是否倒序查询。
  --table_format
    optional    string    query    表格式。支持HIVE,ICEBERG,LANCE,PAIMON
  --table_name_pattern
    optional    string    query    表名称通配符。只能包含中文、字母、数字和_|*.-特殊字符，且长度为1~256个字符。
  --table_type
    optional    string    query    表类型：MANAGED_TABLE-内表、EXTERNAL_TABLE-外表、VIRTUAL_VIEW-视图、MATERIALIZED_VIEW-物化视图、DICTIONARY_TABLE字典表、LAKE_TABLE内表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation ListTables --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListTables --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "catalog_name": "value",
    "database_name": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "deleted": true,
    "filter": "value",
    "include_fields": "value",
    "limit": 1,
    "marker": "value",
    "reverse_page": true,
    "table_format": "value",
    "table_name_pattern": "value",
    "table_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation ListTables --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tables.[N].catalog_name
    string    catalog名字
  tables.[N].database_name
    string    数据库名字
  tables.[N].table_name
    string    表名字
  tables.[N].create_time
    string    表创建时间
  tables.[N].last_access_time
    string    最后访问时间
  tables.[N].update_time
    string    表元数据最后一次修改时间
  tables.[N].last_analyzed_time
    string    上一次做列级别的统计信息计算的时间
  tables.[N].owner
    string    用户信息
  tables.[N].owner_type
    string    用户类型
  tables.[N].parameters.{*}
    string    参数
  tables.[N].partition_keys.[N].column_type
    string    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  tables.[N].partition_keys.[N].column_name
    string    列名
  tables.[N].partition_keys.[N].comment
    string    列描述信息
  tables.[N].partition_keys.[N].advance_column_type
    string    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  tables.[N].retention
    integer    表保留时间
  tables.[N].storage_descriptor.columns.[N].column_type
    string    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  tables.[N].storage_descriptor.columns.[N].column_name
    string    列名
  tables.[N].storage_descriptor.columns.[N].comment
    string    列描述信息
  tables.[N].storage_descriptor.columns.[N].advance_column_type
    string    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  tables.[N].storage_descriptor.location
    string    存储路径
  tables.[N].storage_descriptor.compressed
    boolean    是否启用数据压缩
  tables.[N].storage_descriptor.input_format
    string    输入格式
  tables.[N].storage_descriptor.output_format
    string    输出格式
  tables.[N].storage_descriptor.number_of_buckets
    integer    分桶的桶数量
  tables.[N].storage_descriptor.bucket_columns.[N]
    array<string>    分桶字段
  tables.[N].storage_descriptor.sort_columns.[N].column
    string    列的名称
  tables.[N].storage_descriptor.sort_columns.[N].sort_order
    integer    指示是按升序 (== 1) 还是降序 (==0) 对列进行排序
  tables.[N].storage_descriptor.serde_info.name
    string    名字信息
  tables.[N].storage_descriptor.serde_info.serialization_library
    string    实现序列化/反序列化的类
  tables.[N].storage_descriptor.serde_info.parameters.{*}
    string    参数数组。
    key最小值1，最大值255
    value最大值4000
  tables.[N].storage_descriptor.parameters.{*}
    string    存储描述符的参数。
    key最小长度为1，最大长度为255.
    value最大长度为4000
  tables.[N].storage_descriptor.skewed_info.skewed_column_names.[N]
    array<string>    数据偏移列的列表
  tables.[N].storage_descriptor.skewed_info.skewed_column_value_location_maps.{*}
    string    偏斜值和地址的映射关系.
  tables.[N].storage_descriptor.skewed_info.skewed_column_values.[N].[N]
    array<string>    -
  tables.[N].storage_descriptor.stored_as_sub_directories
    boolean    数据是否会存放在子目录中
  tables.[N].table_format
    string    表格式,支持HIVE,ICEBERG,LANCE,PAIMON
  tables.[N].table_type
    string    表类型
  tables.[N].comments
    string    表描述信息
  tables.[N].view_expanded_text
    string    如果表是视图，则为视图的扩展文本；否则为 null
  tables.[N].view_original_text
    string    如果表是视图，则为视图的原始文本；否则为 null
  tables.[N].catalog_id
    string    catalogID
  tables.[N].database_id
    string    数据库ID
  tables.[N].table_id
    string    表ID
  tables.[N].table_status
    integer    表状态，0表示正常，1表示删除中，2表示已删除，3表示恢复中，4表示清除中，5~13表示元数据更新、创建、失败、异常等中间状态
  tables.[N].external_table_id
    string    用户端表id，创建时指定，不可修改
  tables.[N].data_statistic_enable
    boolean    数据概况统计开关。默认状态为开，修改table开关状态后，还需检查所属database的开关状态
  tables.[N].version_id
    string    版本ID
  page_info.current_count
    integer    本次返回的对象个数
  page_info.next_marker
    string    下一页查询地址
  page_info.previous_marker
    string    上一页查询地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null,
    "previous_marker": null
  },
  "tables": [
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
      "table_format": "HIVE",
      "table_name": "www",
      "table_type": "MANAGED_TABLE",
      "update_time": null,
      "view_expanded_text": "",
      "view_original_text": ""
    }
  ]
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
