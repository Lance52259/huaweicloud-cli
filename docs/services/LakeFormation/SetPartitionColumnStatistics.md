# SetPartitionColumnStatistics

批量设置分区的统计信息

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/tables/{{table_name}}/partitions/column-statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --need_merge
    required    boolean    body    是否合入原有统计信息
  --statistics.[N].column_statistics_desc.last_analyzed_time
    required    string    body    最后统计时间
  --statistics.[N].column_statistics_objects.[N].column_name
    required    string    body    数据列名
  --statistics.[N].column_statistics_objects.[N].column_type
    required    string    body    数据类型，字段类型包括array bigint binary boolean char date decimal double float int interval map set smallint string struct timestamp tinyint union varchar
  --statistics.[N].column_statistics_objects.[N].data_type
    required    string    body    统计信息类型
  --statistics.[N].column_statistics_desc.partition_values.[N]
    optional    array<string>    body    分区值的列表
  --statistics.[N].column_statistics_objects.[N].binary_statistics_data.average_length
    optional    number    body    列中字节数组的平均长度
  --statistics.[N].column_statistics_objects.[N].binary_statistics_data.maximum_length
    optional    integer    body    列中字节数组的最大值
  --statistics.[N].column_statistics_objects.[N].binary_statistics_data.number_of_null
    optional    integer    body    列中空值个数
  --statistics.[N].column_statistics_objects.[N].boolean_statistics_data.number_of_false
    optional    integer    body    列中为假的数量
  --statistics.[N].column_statistics_objects.[N].boolean_statistics_data.number_of_null
    optional    integer    body    列中为空的数量
  --statistics.[N].column_statistics_objects.[N].boolean_statistics_data.number_of_true
    optional    integer    body    列中为真的数量
  --statistics.[N].column_statistics_objects.[N].date_statistics_data.bit_vector
    optional    string    body    估算唯一值使用的位图
  --statistics.[N].column_statistics_objects.[N].date_statistics_data.maximum_value
    optional    string    body    列中的最大时间戳
  --statistics.[N].column_statistics_objects.[N].date_statistics_data.minimum_value
    optional    string    body    列中的最小时间戳
  --statistics.[N].column_statistics_objects.[N].date_statistics_data.number_of_distinct_value
    optional    integer    body    列中去重后的时间戳个数
  --statistics.[N].column_statistics_objects.[N].date_statistics_data.number_of_null
    optional    integer    body    列中空值个数
  --statistics.[N].column_statistics_objects.[N].decimal_statistics_data.bit_vector
    optional    string    body    估算唯一值使用的位图
  --statistics.[N].column_statistics_objects.[N].decimal_statistics_data.maximum_value.scale
    optional    integer    body    整数部分
  --statistics.[N].column_statistics_objects.[N].decimal_statistics_data.maximum_value.unscaled
    optional    string    body    小数部分
  --statistics.[N].column_statistics_objects.[N].decimal_statistics_data.minimum_value.scale
    optional    integer    body    整数部分
  --statistics.[N].column_statistics_objects.[N].decimal_statistics_data.minimum_value.unscaled
    optional    string    body    小数部分
  --statistics.[N].column_statistics_objects.[N].decimal_statistics_data.number_of_distinct_value
    optional    integer    body    列中去重后的小数个数
  --statistics.[N].column_statistics_objects.[N].decimal_statistics_data.number_of_null
    optional    integer    body    列中空值个数
  --statistics.[N].column_statistics_objects.[N].double_statistics_data.bit_vector
    optional    string    body    估算唯一值使用的位图
  --statistics.[N].column_statistics_objects.[N].double_statistics_data.maximum_value
    optional    number    body    列中浮点数最大值
  --statistics.[N].column_statistics_objects.[N].double_statistics_data.minimum_value
    optional    number    body    列中浮点数最小值
  --statistics.[N].column_statistics_objects.[N].double_statistics_data.number_of_distinct_value
    optional    integer    body    列中去重后浮点数个数
  --statistics.[N].column_statistics_objects.[N].double_statistics_data.number_of_null
    optional    integer    body    列中空值个数
  --statistics.[N].column_statistics_objects.[N].long_statistics_data.bit_vector
    optional    string    body    估算唯一值使用的位图
  --statistics.[N].column_statistics_objects.[N].long_statistics_data.maximum_value
    optional    integer    body    列中长整数最大值
  --statistics.[N].column_statistics_objects.[N].long_statistics_data.minimum_value
    optional    integer    body    列中长整数最小值
  --statistics.[N].column_statistics_objects.[N].long_statistics_data.number_of_distinct_value
    optional    integer    body    列中去重后的长整数个数
  --statistics.[N].column_statistics_objects.[N].long_statistics_data.number_of_null
    optional    integer    body    列中空值个数
  --statistics.[N].column_statistics_objects.[N].string_statistics_data.average_length
    optional    number    body    列中字符串平均长度
  --statistics.[N].column_statistics_objects.[N].string_statistics_data.bit_vector
    optional    string    body    估算唯一值使用的位图
  --statistics.[N].column_statistics_objects.[N].string_statistics_data.maximum_length
    optional    integer    body    列中字符串最长长度
  --statistics.[N].column_statistics_objects.[N].string_statistics_data.number_of_distinct_value
    optional    integer    body    列中去重后字符串个数
  --statistics.[N].column_statistics_objects.[N].string_statistics_data.number_of_null
    optional    integer    body    列中空值个数
```

## 请求示例

1. 执行 `hcloud LakeFormation SetPartitionColumnStatistics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation SetPartitionColumnStatistics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "need_merge": true,
    "statistics": [
      {
        "column_statistics_desc": {
          "last_analyzed_time": "value",
          "partition_values": [
            {}
          ]
        },
        "column_statistics_objects": [
          {
            "binary_statistics_data": {
              "average_length": 1,
              "maximum_length": 1,
              "number_of_null": 1
            },
            "boolean_statistics_data": {
              "number_of_false": 1,
              "number_of_null": 1,
              "number_of_true": 1
            },
            "column_name": "value",
            "column_type": "value",
            "data_type": "value",
            "date_statistics_data": {
              "bit_vector": "value",
              "maximum_value": "value",
              "minimum_value": "value",
              "number_of_distinct_value": 1,
              "number_of_null": 1
            },
            "decimal_statistics_data": {
              "bit_vector": "value",
              "maximum_value": {
                "scale": 1,
                "unscaled": "value"
              },
              "minimum_value": {
                "scale": 1,
                "unscaled": "value"
              },
              "number_of_distinct_value": 1,
              "number_of_null": 1
            },
            "double_statistics_data": {
              "bit_vector": "value",
              "maximum_value": 1,
              "minimum_value": 1,
              "number_of_distinct_value": 1,
              "number_of_null": 1
            },
            "long_statistics_data": {
              "bit_vector": "value",
              "maximum_value": 1,
              "minimum_value": 1,
              "number_of_distinct_value": 1,
              "number_of_null": 1
            },
            "string_statistics_data": {
              "average_length": 1,
              "bit_vector": "value",
              "maximum_length": 1,
              "number_of_distinct_value": 1,
              "number_of_null": 1
            }
          }
        ]
      }
    ]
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

```bash
hcloud LakeFormation SetPartitionColumnStatistics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
