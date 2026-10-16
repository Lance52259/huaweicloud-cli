# CreateTable

创建离线数据表。

- 云服务：IoTAnalytics（IoTAnalytics）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/tables`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --columns.[N].column_name
    required    string    body    列名称。
  --columns.[N].type
    required    string    body    列类型。
  --data_type
    required    string    body    新增表的数据类型，目前支持：Parquet、CSV格式。
  --table_name
    required    string    body    新增表名称。
  --columns.[N].description
    optional    string    body    列描述。
  --columns.[N].is_partition_column
    optional    boolean    body    是否分区列。
  --data_source
    optional    string    body    数据来源。来源类型有：pipeline, default. 默认为default.
  --data_store_id
    optional    string    body    仅当数据来源为pipeline时使用。数据的Data Store ID.
  --date_format
    optional    string    body    用户自定义日期类型，默认格式为“yyyy-MM-dd”。日期格式字符定义详见表3。只有CSV和JSON类型数据具有该属性。
  --delimiter
    optional    string    body    用户自定义数据分隔符。只有CSV类型数据具有该属性。
  --description
    optional    string    body    新增表的描述信息。
  --escape_char
    optional    string    body    用户自定义转义字符，默认为反斜杠（即\）。只有CSV类型数据具有该属性。
  --quote_char
    optional    string    body    用户自定义引用字符，默认为双引号（即“"”）。只有CSV类型数据具有该属性。
  --table_alias
    optional    string    body    新增表别名。只能包含数字、英文字母、中文字符、下划线以及中划线。长度为0~32。
  --tags
    optional    string    body    标签。只能包含数字、英文字母、中文字符、下划线、中划线、逗号以及斜杠。长度为0~128。
  --timestamp_format
    optional    string    body    用户自定义时间类型。默认格式为“yyyy-MM-dd HH:mm:ss”。时间戳格式字符定义详见表3。只有CSV和JSON类型数据具有该属性。
  --with_column_header
    optional    boolean    body    表数据是否包含表头。只有CSV类型数据具有该属性。
```

## 请求示例

1. 执行 `hcloud IoTAnalytics CreateTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTAnalytics CreateTable --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "columns": [
      {
        "column_name": "value",
        "description": "value",
        "is_partition_column": true,
        "type": "value"
      }
    ],
    "data_source": "value",
    "data_store_id": "value",
    "data_type": "value",
    "date_format": "value",
    "delimiter": "value",
    "description": "value",
    "escape_char": "value",
    "quote_char": "value",
    "table_alias": "value",
    "table_name": "value",
    "tags": "value",
    "timestamp_format": "value",
    "with_column_header": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IoTAnalytics CreateTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  table_id
    string    表ID。
  table_name
    string    表名称。
  table_alias
    string    表别名。
  created_time
    string    表创建时间。
  modified_time
    string    表更新时间。
  data_location
    string    数据存储位置，分为IoTA和VIEW
  data_type
    string    数据类型，包括“csv”，“parquet”。
  data_source
    string    数据来源。来源类型有：pipeline, default. 默认为default.
  table_type
    string    表类型:IoTA表为MANAGED, View为VIEW
  description
    string    表的描述信息。
  partition_columns.[N]
    array<string>    分区字段。只有OBS分区表有该参数，其他表没有该参数。
  data_store_id
    string    仅当数据来源为pipeline时返回。Data Store ID.
  tags
    string    标签。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_time": "string",
  "data_location": "string",
  "data_source": "string",
  "data_store_id": "string",
  "data_type": "string",
  "description": "string",
  "modified_time": "string",
  "partition_columns": [
    "string"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
