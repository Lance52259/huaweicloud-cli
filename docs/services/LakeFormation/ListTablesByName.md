# ListTablesByName

根据表名查询数据库下的表信息列表

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/tables/list-by-names`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    catalog名字
  --database_name
    required    string    path    数据库名字
  --instance_id
    required    string    path    实例ID
  --table_names.[N]
    required    array<string>    body    被查询表的名字列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation ListTablesByName --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListTablesByName --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "table_names": [
      {}
    ]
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
hcloud LakeFormation ListTablesByName --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].catalog_name
    string    catalog名字
  [N].database_name
    string    数据库名字
  [N].table_name
    string    表名字
  [N].create_time
    string    表创建时间
  [N].last_access_time
    string    最后访问时间
  [N].update_time
    string    表元数据最后一次修改时间
  [N].last_analyzed_time
    string    上一次做列级别的统计信息计算的时间
  [N].owner
    string    用户信息
  [N].owner_type
    string    用户类型
  [N].parameters.{*}
    string    参数
  [N].partition_keys.[N].column_type
    string    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  [N].partition_keys.[N].column_name
    string    列名
  [N].partition_keys.[N].comment
    string    列描述信息
  [N].partition_keys.[N].advance_column_type
    string    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  [N].retention
    integer    表保留时间
  [N].storage_descriptor.columns.[N].column_type
    string    列类型，包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  [N].storage_descriptor.columns.[N].column_name
    string    列名
  [N].storage_descriptor.columns.[N].comment
    string    列描述信息
  [N].storage_descriptor.columns.[N].advance_column_type
    string    用户自定义类型名称，当且仅当column_type为struct，字段可填写。该字段存在值时，表示用户自定义的高阶类型
  [N].storage_descriptor.location
    string    存储路径
  [N].storage_descriptor.compressed
    boolean    是否启用数据压缩
  [N].storage_descriptor.input_format
    string    输入格式
  [N].storage_descriptor.output_format
    string    输出格式
  [N].storage_descriptor.number_of_buckets
    integer    分桶的桶数量
  [N].storage_descriptor.bucket_columns.[N]
    array<string>    分桶字段
  [N].storage_descriptor.sort_columns.[N].column
    string    列的名称
  [N].storage_descriptor.sort_columns.[N].sort_order
    integer    指示是按升序 (== 1) 还是降序 (==0) 对列进行排序
  [N].storage_descriptor.serde_info.name
    string    名字信息
  [N].storage_descriptor.serde_info.serialization_library
    string    实现序列化/反序列化的类
  [N].storage_descriptor.serde_info.parameters.{*}
    string    参数数组。
    key最小值1，最大值255
    value最大值4000
  [N].storage_descriptor.parameters.{*}
    string    存储描述符的参数。
    key最小长度为1，最大长度为255.
    value最大长度为4000
  [N].storage_descriptor.skewed_info.skewed_column_names.[N]
    array<string>    数据偏移列的列表
  [N].storage_descriptor.skewed_info.skewed_column_value_location_maps.{*}
    string    偏斜值和地址的映射关系.
  [N].storage_descriptor.skewed_info.skewed_column_values.[N].[N]
    array<string>    -
  [N].storage_descriptor.stored_as_sub_directories
    boolean    数据是否会存放在子目录中
  [N].table_format
    string    表格式,支持HIVE,ICEBERG,LANCE,PAIMON
  [N].table_type
    string    表类型
  [N].comments
    string    表描述信息
  [N].view_expanded_text
    string    如果表是视图，则为视图的扩展文本；否则为 null
  [N].view_original_text
    string    如果表是视图，则为视图的原始文本；否则为 null
  [N].catalog_id
    string    catalogID
  [N].database_id
    string    数据库ID
  [N].table_id
    string    表ID
  [N].table_status
    integer    表状态，0表示正常，1表示删除中，2表示已删除，3表示恢复中，4表示清除中，5~13表示元数据更新、创建、失败、异常等中间状态
  [N].external_table_id
    string    用户端表id，创建时指定，不可修改
  [N].data_statistic_enable
    boolean    数据概况统计开关。默认状态为开，修改table开关状态后，还需检查所属database的开关状态
  [N].version_id
    string    版本ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog_name": "hive",
  "comments": "",
  "create_time": "2022-11-23T02:34:23.000+00:00",
  "database_name": "dba",
  "last_access_time": "1969-12-31T23:59:59.000+00:00",
  "owner": "owner",
  "owner_type": "USER",
  "parameters": {
    "classification": "avro",
    "transient_lastDdlTime": "1669170863"
  },
  "partition_keys": [],
  "retention": 0,
  "storage_descriptor": {
    "bucket_columns": [],
    "columns": [
      {
        "column_name": "a",
        "column_type": "int",
        "comment": "a"
      }
    ],
    "compressed": true,
    "input_format": "org.apache.hadoop.hive.ql.io.avro.AvroContainerInputFormat",
    "location": "obs://lakeformation-test/test/aa",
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
  "table_name": "aa",
  "table_type": "MANAGED_TABLE",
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
