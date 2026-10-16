# ShowTable

该API用于描述指定表的元数据信息。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/databases/{{database_name}}/tables/{{table_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --database_name
    required    string    path    待描述的表所在的数据库名称。
  --table_name
    required    string    path    待描述表的名称。
```

## 请求示例

```bash
hcloud DLI ShowTable --cli-profile=profileName --project_id=value --database_name=value --table_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  column_count
    integer    表的总列数。
  columns
    array    表的列信息，包含列名称、类型和描述信息。
  columns.column_name
    string    列的名称。
  columns.description
    string    列的描述信息。
  columns.is_partition_column
    boolean    表示该列是否为分区列。“true”表示为分区列，“false”为非分区列，默认为“false”。
  columns.type
    string    列的数据类型。
  create_table_sql
    string    建表的语句
  data_location
    string    数据存储的路径，以“s3a”开头。
  data_type
    string    数据类型，包括“csv”，“parquet”，“orc”，“json”，“carbon”和“avro”。
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
  storage_properties
    array    存储属性，以“key/value”的格式出现，包含delimiter，escape，quote，header，dateformat，timestampformat参数。
  table_comment
    string    表的注释。
  table_type
    string    表类型，包括“MANAGED”，“EXTERNAL”和“VIEW”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "column_count": 3,
  "columns": [
    {
      "column_name": "column1",
      "description": "test",
      "is_partition_column": true,
      "type": "string"
    }
  ],
  "create_table_sql": "string",
  "data_location": "s3a://uquery/test.csv",
  "data_type": "csv",
  "is_success": true,
  "message": "message",
  "storage_properties": [
    {}
  ],
  "table_comment": "string",
  "table_type": "MANAGED"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
