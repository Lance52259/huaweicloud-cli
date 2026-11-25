# BatchExchangePartitions

Exchange the partitions between two tables

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/tables/{{table_name}}/partitions/batch-exchange`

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
  --table_name
    required    string    path    表名称
  --dest_database_name
    required    string    body    目的分区所属的database
  --dest_table_name
    required    string    body    目的分区所属的table
  --partition_specification.{*}
    required    string    body    分区的键值
  --dest_catalog_name
    optional    string    body    目的分区所属的catalog
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation BatchExchangePartitions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation BatchExchangePartitions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dest_catalog_name": "hive",
    "dest_database_name": "default",
    "dest_table_name": "tbl",
    "partition_specification": {
      "{*}": "value"
    }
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
hcloud LakeFormation BatchExchangePartitions --cli-profile=profileName --cli-jsonInput=request.json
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
  [N].partition_values.[N]
    array<string>    分区值的列表
  [N].create_time
    string    创建时间
  [N].last_access_time
    string    最后访问时间
  [N].parameters.{*}
    string    参数表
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
  [N].catalog_id
    string    catalogID。
  [N].database_id
    string    数据库ID。
  [N].partition_id
    string    分区ID。
  [N].table_id
    string    表ID。
  [N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "catalog_id": "string",
    "catalog_name": "catalog1",
    "create_time": "string",
    "database_id": "string",
    "database_name": "database1",
    "last_access_time": "string",
    "parameters": {
      "{*}": "string"
    },
    "partition_id": "string",
    "partition_values": [
      "string"
    ],
    "storage_descriptor": {
      "bucket_columns": [
        "string"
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
        "{*}": "string"
      },
      "serde_info": "string",
      "skewed_info": "string",
      "sort_columns": [
        {
          "column": "string",
          "sort_order": 0
        }
      ],
      "stored_as_sub_directories": true
    },
    "table_id": "string",
    "table_name": "table1",
    "update_time": "string"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "common_error_code": "CMM.1008",
  "error_code": "lakeformation.00010003",
  "error_msg": "failed",
  "solution_msg": "Please use correct instance id."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
