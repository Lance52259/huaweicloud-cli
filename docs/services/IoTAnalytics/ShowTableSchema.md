# ShowTableSchema

查询离线数据表结构。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/tables/{{table_id}}/schema`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --table_id
    required    string    path    表ID。
```

## 请求示例

```bash
hcloud IoTAnalytics ShowTableSchema --cli-profile=profileName --project_id=value --table_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  table_id
    string    表ID。
  table_name
    string    表名。
  table_alias
    string    表别名。
  tags
    string    标签。
  column_count
    integer    表的总列数。
  columns.[N].column_name
    string    列名称。
  columns.[N].description
    string    列描述。
  columns.[N].type
    string    列类型。
  columns.[N].is_partition_column
    boolean    是否分区列。
  table_type
    string    表类型，包括“MANAGED”，“EXTERNAL”和“VIEW”。
  data_type
    string    数据类型，包括“csv”，“parquet”。
  data_location
    string    数据存储的路径，以“s3a”开头。
  storage_properties.[N].key
    string    键。
  storage_properties.[N].value
    string    值。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "column_count": 0,
  "columns": [
    {
      "column_name": "string",
      "description": "string",
      "is_partition_column": true,
      "type": "string"
    }
  ],
  "data_location": "string",
  "data_type": "string",
  "storage_properties": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "table_alias": "string",
  "table_id": "string",
  "table_name": "string",
  "table_type": "string",
  "tags": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
